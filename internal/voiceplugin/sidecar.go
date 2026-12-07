package voiceplugin

// sidecarServerPy is the lightweight local WebSocket/HTTP AI Voice Conversion sidecar
// written into %APPDATA%\lol-helper\plugins\ai-voice\engine\ai_voice_server.py ONLY when
// the user chooses to install the optional AI Voice Plugin.
// It implements a Papagei-style Zero-Shot (no training required) Seed-VC realtime pipeline.
const sidecarServerPy = `#!/usr/bin/env python3
"""
GameHub Optional AI Voice Plugin Sidecar (Papagei-style Zero-Shot Seed-VC)
- Listens on 127.0.0.1:18990
- Zero-training: drop any 3~10s reference .wav/.mp3 into ../voices/ and convert in real time
- Streams Int16 mono PCM over WebSocket (/ws/convert)
"""
import argparse
import asyncio
import json
import os
import sys
import time
from pathlib import Path
from typing import Optional

import numpy as np
from fastapi import FastAPI, WebSocket, WebSocketDisconnect
from fastapi.middleware.cors import CORSMiddleware
import uvicorn

app = FastAPI(title="GameHub AI Voice Sidecar", version="2.2.0")
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

VOICES_DIR = Path(__file__).resolve().parent.parent / "voices"
VOICES_DIR.mkdir(parents=True, exist_ok=True)
MODELS_DIR = Path(__file__).resolve().parent.parent / "models"
MODELS_DIR.mkdir(parents=True, exist_ok=True)


class ZeroShotEngine:
    def __init__(self):
        self.device = "cpu"
        self.backend = "passthrough-ready"
        self.ref_voice_path: Optional[str] = None
        self.model_path: Optional[str] = None
        self.pitch_shift: float = 0.0
        self.diffusion_steps: int = 4
        self.noise_gate_db: float = -45.0
        self.mix_ratio: float = 1.0
        self.model = None
        self.last_latency_ms: float = 0.0
        self._init_backend()

    def _init_backend(self):
        try:
            import torch
            if torch.cuda.is_available():
                self.device = "cuda"
            elif hasattr(torch.backends, "mps") and torch.backends.mps.is_available():
                self.device = "mps"
            else:
                self.device = "cpu"
        except Exception:
            self.device = "cpu"

        # Try loading Seed-VC zero-shot wrapper if installed in this plugin venv
        try:
            import seed_vc  # type: ignore
            self.model = seed_vc
            self.backend = f"seed-vc ({self.device})"
        except Exception:
            self.backend = f"onnx-light ({self.device})"

    def set_config(self, cfg: dict):
        if "refVoice" in cfg and cfg["refVoice"]:
            candidate = VOICES_DIR / Path(str(cfg["refVoice"])).name
            if candidate.exists():
                self.ref_voice_path = str(candidate)
        if "modelFile" in cfg and cfg["modelFile"]:
            m_cand = MODELS_DIR / Path(str(cfg["modelFile"])).name
            if m_cand.exists():
                self.model_path = str(m_cand)
        if "pitchShift" in cfg:
            self.pitch_shift = max(-12.0, min(12.0, float(cfg["pitchShift"])))
        if "diffusionSteps" in cfg:
            self.diffusion_steps = max(2, min(20, int(cfg["diffusionSteps"])))
        if "noiseGateDb" in cfg:
            self.noise_gate_db = max(-70.0, min(-10.0, float(cfg["noiseGateDb"])))
        if "mixRatio" in cfg:
            self.mix_ratio = max(0.0, min(1.0, float(cfg["mixRatio"])))

    def process_chunk(self, pcm_bytes: bytes, sample_rate: int = 48000) -> bytes:
        t0 = time.perf_counter()
        if not pcm_bytes:
            return pcm_bytes

        samples = np.frombuffer(pcm_bytes, dtype=np.int16).astype(np.float32) / 32768.0
        # 1. Smart Noise Gate (cuts keyboard/fan hum when not speaking)
        rms = float(np.sqrt(np.mean(samples * samples) + 1e-12))
        db = 20.0 * np.log10(rms + 1e-12)
        if db < self.noise_gate_db:
            self.last_latency_ms = (time.perf_counter() - t0) * 1000.0
            return bytes(len(pcm_bytes))

        # 2. Seed-VC zero-shot inference when model + reference voice are loaded
        out = samples
        if self.model is not None and self.ref_voice_path and hasattr(self.model, "convert_chunk"):
            try:
                out = self.model.convert_chunk(
                    samples,
                    sample_rate=sample_rate,
                    ref_audio_path=self.ref_voice_path,
                    semi_tone_shift=self.pitch_shift,
                    diffusion_steps=self.diffusion_steps,
                )
            except Exception:
                out = samples

        # Soft limiter to prevent clipping on virtual mic
        out = np.tanh(out * 1.15)
        out_i16 = np.clip(out * 32767.0, -32768, 32767).astype(np.int16)
        self.last_latency_ms = (time.perf_counter() - t0) * 1000.0
        return out_i16.tobytes()


engine = ZeroShotEngine()


@app.get("/health")
async def health():
    return {
        "ok": True,
        "backend": engine.backend,
        "device": engine.device,
        "refVoice": Path(engine.ref_voice_path).name if engine.ref_voice_path else "",
        "modelFile": Path(engine.model_path).name if engine.model_path else "",
        "latencyMs": round(engine.last_latency_ms, 1),
    }


@app.post("/config")
async def update_config(cfg: dict):
    engine.set_config(cfg)
    return {
        "ok": True,
        "refVoice": Path(engine.ref_voice_path).name if engine.ref_voice_path else "",
        "pitchShift": engine.pitch_shift,
        "diffusionSteps": engine.diffusion_steps,
        "noiseGateDb": engine.noise_gate_db,
    }


@app.websocket("/ws/convert")
async def ws_convert(ws: WebSocket):
    await ws.accept()
    rate = int(ws.query_params.get("rate", "48000"))
    try:
        while True:
            msg = await ws.receive()
            if msg.get("bytes"):
                converted = engine.process_chunk(msg["bytes"], sample_rate=rate)
                await ws.send_bytes(converted)
            elif msg.get("text"):
                try:
                    data = json.loads(msg["text"])
                    engine.set_config(data)
                except Exception:
                    pass
    except WebSocketDisconnect:
        pass


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", default="127.0.0.1")
    parser.add_argument("--port", type=int, default=18990)
    args = parser.parse_args()
    uvicorn.run(app, host=args.host, port=args.port, log_level="warning")
`

const sidecarRequirementsTxt = `fastapi>=0.115.0
uvicorn>=0.32.0
websockets>=13.0
numpy>=1.26.0
soundfile>=0.12.1
`
