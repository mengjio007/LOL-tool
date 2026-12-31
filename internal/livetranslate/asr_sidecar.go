package livetranslate

// Embedded lightweight Python FastAPI ASR sidecar powered by Silero-VAD + SenseVoiceSmall (int8 ONNX).
// Optimized for weak CPUs (e.g. i5-1155G7 AVX-512/VNNI) with multi-layer breath/BGM/hallucination filtering.
const asrServerPy = `#!/usr/bin/env python3
# -*- coding: utf-8 -*-
import argparse
import asyncio
import json
import os
import re
import threading
import time
from pathlib import Path

import numpy as np
import sherpa_onnx
import uvicorn
from fastapi import FastAPI, WebSocket, WebSocketDisconnect
from fastapi.middleware.cors import CORSMiddleware

BASE_DIR = Path(__file__).resolve().parent.parent
MODELS_DIR = BASE_DIR / "models"
SV_MODEL = MODELS_DIR / "sensevoice" / "model.int8.onnx"
SV_TOKENS = MODELS_DIR / "sensevoice" / "tokens.txt"
VAD_MODEL = MODELS_DIR / "silero_vad.onnx"

app = FastAPI(title="GameHub LiveTranslate ASR")
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

TAG_RE = re.compile(r"<\|[^|>]*\|>")
NON_SPEECH_EVENTS = ("<|BGM|>", "<|Applause|>", "<|Laughter|>", "<|Cry|>", "<|Sneeze|>", "<|Breath|>", "<|Cough|>")

# Pure breath/moan/filler regex for Japanese/Chinese/punctuation-only outputs
JA_FILLER_ONLY_RE = re.compile(
    r"^[\sぁあぃいぅうぇえぉおんっッァアィイゥウェエォオンはふひほへー〜~…・、。！？!?,.\-—_♪♡♥*＊\"'()（）\[\]]+$"
)
# Repeated single-kana stutters/moans like "あっあっあっ" or "はぁはぁ"
JA_REPEAT_MOAN_RE = re.compile(
    r"^(?:[ぁあぃいぅうぇえぉおんっはふひほへや][ぁあぃいぅうぇえぉおんっー〜~！!。、\s]*){1,6}$"
)
MEANINGFUL_CHAR_RE = re.compile(r"[\u3040-\u30ff\u3400-\u9fffA-Za-z0-9]")

JA_NOISE_PHRASES = {
    "あ", "ああ", "あああ", "あー", "あっ", "ん", "んん", "んっ", "んー",
    "はあ", "はぁ", "はっ", "ふう", "ふぅ", "えっ", "うっ", "いっ", "おっ",
    "きゃあ", "きゃっ", "ひゃっ", "やっ", "うん", "ううん",
    "ご視聴ありがとうございました", "チャンネル登録お願いします",
}


def is_noise_text(raw_text: str, filter_level: str, duration_sec: float) -> tuple[bool, str]:
    # Inspect SenseVoice event tags before stripping
    tags = TAG_RE.findall(raw_text)
    has_non_speech_tag = any(t in NON_SPEECH_EVENTS for t in tags)
    cleaned = TAG_RE.sub("", raw_text).strip()
    if not cleaned:
        return True, ""

    meaningful = MEANINGFUL_CHAR_RE.findall(cleaned)
    if len(meaningful) == 0:
        return True, ""

    if filter_level == "loose":
        return False, cleaned

    compact = re.sub(r"[\s、。！？!?,.\-—~～…・♪♡♥]+", "", cleaned)
    if compact in JA_NOISE_PHRASES:
        return True, ""

    if filter_level == "strict":
        if has_non_speech_tag and len(compact) <= 5:
            return True, ""
        if len(compact) <= 1:
            return True, ""
        if JA_FILLER_ONLY_RE.match(cleaned):
            return True, ""
        if duration_sec < 0.75 and len(compact) <= 2:
            return True, ""
        # Drop pure repeated single-kana moans/breaths
        if len(set(compact)) <= 2 and len(compact) >= 3 and re.match(r"^[ぁ-んァ-ンー〜]+$", compact):
            return True, ""
    else:  # normal
        if has_non_speech_tag and len(compact) <= 3:
            return True, ""
        if JA_FILLER_ONLY_RE.match(cleaned) and len(compact) <= 4:
            return True, ""

    return False, cleaned


class ASREngine:
    def __init__(self):
        self.lock = threading.Lock()
        self.ready = False
        self.error = ""
        self.last_latency_ms = 0
        self.recognizer = None
        self.current_lang = "ja"
        self.num_threads = max(2, min(8, (os.cpu_count() or 4) // 2 + 2))
        self._load("ja")

    def _map_lang(self, lang: str) -> str:
        l = (lang or "ja").strip().lower()
        if l in ("auto", ""):
            return ""
        if l in ("ja", "en", "ko", "zh", "yue"):
            return l
        return ""

    def _load(self, lang: str):
        try:
            if not SV_MODEL.exists() or not SV_TOKENS.exists() or not VAD_MODEL.exists():
                self.error = "ASR 模型文件缺失，请先点击一键安装"
                return
            mapped = self._map_lang(lang)
            self.recognizer = sherpa_onnx.OfflineRecognizer.from_sense_voice(
                model=str(SV_MODEL),
                tokens=str(SV_TOKENS),
                num_threads=self.num_threads,
                use_itn=True,
                language=mapped,
                debug=False,
            )
            self.current_lang = lang if lang else "auto"
            self.ready = True
            self.error = ""
        except Exception as e:
            self.error = str(e)

    def ensure_language(self, lang: str):
        norm = (lang or "ja").strip().lower()
        with self.lock:
            if norm == self.current_lang and self.ready and self.recognizer is not None:
                return
            self._load(norm)

    def create_vad(self, filter_level: str):
        threshold = 0.62 if filter_level == "strict" else (0.50 if filter_level == "normal" else 0.40)
        min_speech = 0.45 if filter_level == "strict" else (0.32 if filter_level == "normal" else 0.22)
        min_silence = 0.28
        cfg = sherpa_onnx.VadModelConfig()
        cfg.silero_vad.model = str(VAD_MODEL)
        cfg.silero_vad.threshold = threshold
        cfg.silero_vad.min_silence_duration = min_silence
        cfg.silero_vad.min_speech_duration = min_speech
        cfg.silero_vad.max_speech_duration = 3.5
        cfg.sample_rate = 16000
        cfg.num_threads = 1
        return sherpa_onnx.VoiceActivityDetector(cfg, buffer_size_in_seconds=20)

    def recognize(self, samples: np.ndarray, lang: str, filter_level: str) -> tuple[str, int, bool]:
        t0 = time.perf_counter()
        self.ensure_language(lang)
        if not self.ready or self.recognizer is None:
            return "", 0, True
        duration_sec = len(samples) / 16000.0
        rms = float(np.sqrt(np.mean(samples * samples) + 1e-12))
        rms_floor = 0.015 if filter_level == "strict" else (0.010 if filter_level == "normal" else 0.005)
        if rms < rms_floor:
            return "", int((time.perf_counter() - t0) * 1000), True

        with self.lock:
            stream = self.recognizer.create_stream()
            stream.accept_waveform(16000, samples.tolist())
            self.recognizer.decode_stream(stream)
            raw_text = stream.result.text or ""
        dt = int((time.perf_counter() - t0) * 1000)
        self.last_latency_ms = dt

        filtered, cleaned = is_noise_text(raw_text, filter_level, duration_sec)
        return cleaned, dt, filtered


engine = ASREngine()


@app.get("/health")
async def health():
    return {
        "ok": engine.ready,
        "ready": engine.ready,
        "error": engine.error,
        "latencyMs": engine.last_latency_ms,
        "threads": engine.num_threads,
    }


@app.websocket("/ws/asr")
async def ws_asr(ws: WebSocket):
    await ws.accept()
    lang = ws.query_params.get("lang", "ja")
    filter_level = ws.query_params.get("filter", "strict")
    engine.ensure_language(lang)
    if not engine.ready:
        await ws.send_json({"type": "error", "error": engine.error or "ASR 未就绪"})
        await ws.close()
        return

    vad = engine.create_vad(filter_level)
    window_size = 512
    pending = np.zeros(0, dtype=np.float32)

    try:
        while True:
            msg = await ws.receive()
            if msg.get("text"):
                try:
                    data = json.loads(msg["text"])
                    if "lang" in data and data["lang"]:
                        lang = str(data["lang"])
                        await asyncio.to_thread(engine.ensure_language, lang)
                    if "filter" in data and str(data["filter"]) in ("strict", "normal", "loose"):
                        new_f = str(data["filter"])
                        if new_f != filter_level:
                            filter_level = new_f
                            vad = engine.create_vad(filter_level)
                except Exception:
                    pass
            elif msg.get("bytes"):
                chunk = np.frombuffer(msg["bytes"], dtype=np.int16).astype(np.float32) / 32768.0
                pending = np.concatenate([pending, chunk])
                while len(pending) >= window_size:
                    vad.accept_waveform(pending[:window_size].tolist())
                    pending = pending[window_size:]

                while not vad.empty():
                    seg = vad.front
                    samples = np.array(seg.samples, dtype=np.float32)
                    vad.pop()
                    if len(samples) < 3200:
                        continue
                    text, dt, filtered = await asyncio.to_thread(engine.recognize, samples, lang, filter_level)
                    if filtered:
                        await ws.send_json({"type": "filtered", "latencyMs": dt})
                    elif text:
                        await ws.send_json({"type": "utterance", "text": text, "latencyMs": dt})
    except WebSocketDisconnect:
        pass


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=18995)
    args = parser.parse_args()
    uvicorn.run(app, host=args.host, port=args.port, log_level="warning")
`

const asrRequirementsTxt = `sherpa-onnx>=1.10.0
fastapi>=0.110.0
uvicorn>=0.29.0
websockets>=12.0
numpy>=1.24.0
`
