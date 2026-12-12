package voiceplugin

// sidecarServerPy is the local WebSocket/HTTP AI Voice Conversion sidecar
// written into %APPDATA%\lol-helper\plugins\ai-voice\engine\ai_voice_server.py ONLY when
// the user installs the optional AI Voice Plugin.
// It implements real RVC v2/v1 .pth neural voice conversion using:
//   - ContentVec (transformers HubertModel, zero fairseq/C++ compiler)
//   - torchfcpe (fast pure-PyTorch F0 pitch estimator)
//   - inferrvc SynthesizerTrnMs768NSFsid / SynthesizerTrnMs256NSFsid
const sidecarServerPy = `#!/usr/bin/env python3
"""
GameHub Optional AI Voice Plugin Sidecar (Real RVC v2/v1 Realtime Engine)
- Listens on 127.0.0.1:18990
- Loads any RVC v2/v1 .pth model from ../models/ (e.g. lanyangyang.pth)
- Streams Int16 mono PCM over WebSocket (/ws/convert) with rolling context + overlap crossfade
"""
import os
import sys
import types
import math
import time
import json
import ssl
import argparse
import asyncio
import threading
import importlib.util
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from typing import Optional

os.environ.setdefault("HF_ENDPOINT", "https://hf-mirror.com")
os.environ.setdefault("HF_HUB_DISABLE_XET", "1")

import numpy as np
from scipy.signal import resample_poly
from fastapi import FastAPI, WebSocket, WebSocketDisconnect
from fastapi.middleware.cors import CORSMiddleware
import uvicorn

app = FastAPI(title="GameHub AI Voice Sidecar", version="2.3.1")
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)

PLUGIN_ROOT = Path(__file__).resolve().parent.parent
VOICES_DIR = PLUGIN_ROOT / "voices"
VOICES_DIR.mkdir(parents=True, exist_ok=True)
MODELS_DIR = PLUGIN_ROOT / "models"
MODELS_DIR.mkdir(parents=True, exist_ok=True)
ASSETS_DIR = PLUGIN_ROOT / "assets"
HUBERT_DIR = ASSETS_DIR / "content-vec-best"
HUBERT_DIR.mkdir(parents=True, exist_ok=True)

HUBERT_CONFIG_URL = "https://hf-mirror.com/lengyue233/content-vec-best/resolve/main/config.json"
HUBERT_BIN_URL = "https://hf-mirror.com/lengyue233/content-vec-best/resolve/main/pytorch_model.bin"


def _load_rvc_models_module():
    """Import inferrvc.infer_pack.models directly without triggering inferrvc/__init__.py (which imports faiss/fairseq)."""
    spec = importlib.util.find_spec("inferrvc")
    if spec and spec.submodule_search_locations:
        pkg = types.ModuleType("inferrvc")
        pkg.__path__ = list(spec.submodule_search_locations)
        sys.modules["inferrvc"] = pkg
    from inferrvc.infer_pack.models import (
        SynthesizerTrnMs256NSFsid,
        SynthesizerTrnMs256NSFsid_nono,
        SynthesizerTrnMs768NSFsid,
        SynthesizerTrnMs768NSFsid_nono,
    )
    return (
        SynthesizerTrnMs256NSFsid,
        SynthesizerTrnMs256NSFsid_nono,
        SynthesizerTrnMs768NSFsid,
        SynthesizerTrnMs768NSFsid_nono,
    )


def _parallel_download(url: str, dst: Path, on_progress=None, workers: int = 12):
    ctx = ssl._create_unverified_context()
    req = urllib.request.Request(url, method="HEAD")
    with urllib.request.urlopen(req, timeout=25, context=ctx) as resp:
        final_url = resp.geturl()
        total = int(resp.headers.get("Content-Length", "0") or "0")
        accept_ranges = "bytes" in (resp.headers.get("Accept-Ranges", "") or "").lower()

    tmp_dst = dst.with_suffix(dst.suffix + ".part")
    if total <= 2 * 1024 * 1024 or not accept_ranges:
        with urllib.request.urlopen(urllib.request.Request(final_url), timeout=120, context=ctx) as resp:
            with open(tmp_dst, "wb") as f:
                while True:
                    buf = resp.read(256 * 1024)
                    if not buf:
                        break
                    f.write(buf)
        tmp_dst.replace(dst)
        if on_progress:
            on_progress(100)
        return

    with open(tmp_dst, "wb") as f:
        f.truncate(total)

    chunk_size = (total + workers - 1) // workers
    done_lock = threading.Lock()
    done_bytes = [0]

    def dl_part(idx: int):
        start = idx * chunk_size
        end = min(total - 1, start + chunk_size - 1)
        if start > end:
            return
        for attempt in range(4):
            try:
                r = urllib.request.Request(final_url, headers={"Range": f"bytes={start}-{end}"})
                with urllib.request.urlopen(r, timeout=60, context=ctx) as resp:
                    pos = start
                    with open(tmp_dst, "r+b") as f:
                        f.seek(pos)
                        while True:
                            buf = resp.read(256 * 1024)
                            if not buf:
                                break
                            f.write(buf)
                            pos += len(buf)
                            with done_lock:
                                done_bytes[0] += len(buf)
                                if on_progress:
                                    pct = min(99, int(done_bytes[0] * 100 / total))
                                    on_progress(pct)
                return
            except Exception:
                if attempt == 3:
                    raise
                time.sleep(1.0)

    with ThreadPoolExecutor(max_workers=workers) as ex:
        futs = [ex.submit(dl_part, i) for i in range(workers)]
        for fut in futs:
            fut.result()

    tmp_dst.replace(dst)
    if on_progress:
        on_progress(100)


class RVCRealtimeEngine:
    def __init__(self):
        self.lock = threading.Lock()
        self.device = "cpu"
        self.cuda_available = False
        self.device_mode = "auto"
        self.is_half = False
        self.backend_status = "正在初始化 RVC 引擎..."
        self.last_error = ""
        self.rvc_ready = False

        self.ref_voice_path: Optional[str] = None
        self.model_path: Optional[str] = None
        self.loaded_model_path: Optional[str] = None
        self.pitch_shift: float = 0.0
        self.diffusion_steps: int = 4
        self.latency_mode: str = "balanced"
        self.noise_gate_db: float = -45.0
        self.mix_ratio: float = 1.0
        self.last_latency_ms: float = 0.0

        self.torch = None
        self.F = None
        self.hubert = None
        self.fcpe = None
        self.net_g = None
        self.tgt_sr = 48000
        self.if_f0 = 1
        self.version = "v2"
        self.rvc_classes = None

        # Start base model loading in background so /health responds immediately
        threading.Thread(target=self._init_base_models, daemon=True).start()

    def _init_base_models(self):
        try:
            import torch
            import torch.nn.functional as F
            self.torch = torch
            self.F = F
            # Always cap CPU threads to half of logical cores so CPU fallback / manual CPU mode never freezes Windows
            cpu_cnt = os.cpu_count() or 4
            torch.set_num_threads(max(2, min(4, cpu_cnt // 2)))
            self.cuda_available = bool(torch.cuda.is_available())
            if self.cuda_available and self.device_mode in ("auto", "cuda"):
                self.device = "cuda"
                self.is_half = True
            else:
                self.device = "cpu"
                self.is_half = False

            self.backend_status = f"加载 RVC 网络结构 ({self.device})..."
            self.rvc_classes = _load_rvc_models_module()

            cfg_file = HUBERT_DIR / "config.json"
            bin_file = HUBERT_DIR / "pytorch_model.bin"
            if not cfg_file.exists() or cfg_file.stat().st_size < 100:
                self.backend_status = "首次下载 ContentVec 配置文件..."
                _parallel_download(HUBERT_CONFIG_URL, cfg_file, workers=1)
            if not bin_file.exists() or bin_file.stat().st_size < 300 * 1024 * 1024:
                self.backend_status = "首次下载 ContentVec 底座 (0%)..."
                _parallel_download(
                    HUBERT_BIN_URL,
                    bin_file,
                    on_progress=lambda p: setattr(self, "backend_status", f"首次下载 ContentVec 底座 ({p}%)..."),
                    workers=12,
                )

            self.backend_status = f"加载 ContentVec 底座 ({self.device})..."
            from transformers import HubertModel
            hubert = HubertModel.from_pretrained(str(HUBERT_DIR), local_files_only=True)
            hubert = hubert.to(self.device).eval()
            if self.is_half:
                hubert = hubert.half()
            self.hubert = hubert

            self.backend_status = f"加载 FCPE 音高模型 ({self.device})..."
            import torchfcpe
            self.fcpe = torchfcpe.spawn_bundled_infer_model(device=self.device)

            self.rvc_ready = True
            self.last_error = ""
            self.backend_status = f"RVC 就绪 ({self.device})"
            # If a model was already selected while initializing, load it now
            if self.model_path:
                self._ensure_model_loaded(self.model_path)
        except Exception as e:
            self.last_error = str(e)
            self.backend_status = f"RVC 初始化失败: {str(e)[:80]}"

    def _ensure_model_loaded(self, pth_path: str):
        if not self.rvc_ready or not pth_path or not os.path.exists(pth_path):
            return
        with self.lock:
            if self.loaded_model_path == pth_path and self.net_g is not None:
                return
            try:
                name = Path(pth_path).name
                self.backend_status = f"加载音色 {name}..."
                torch = self.torch
                cpt = torch.load(pth_path, map_location="cpu", weights_only=False)
                tgt_sr = int(cpt["config"][-1])
                cpt["config"][-3] = cpt["weight"]["emb_g.weight"].shape[0]
                if_f0 = int(cpt.get("f0", 1))
                version = str(cpt.get("version", "v1"))
                S256, S256_nono, S768, S768_nono = self.rvc_classes
                if version == "v1":
                    net_g = S256(*cpt["config"], is_half=self.is_half) if if_f0 == 1 else S256_nono(*cpt["config"])
                else:
                    net_g = S768(*cpt["config"], is_half=self.is_half) if if_f0 == 1 else S768_nono(*cpt["config"])
                if hasattr(net_g, "enc_q"):
                    del net_g.enc_q
                net_g.load_state_dict(cpt["weight"], strict=False)
                net_g.eval().to(self.device)
                if self.is_half:
                    net_g = net_g.half()

                self.net_g = net_g
                self.tgt_sr = tgt_sr
                self.if_f0 = if_f0
                self.version = version
                self.loaded_model_path = pth_path
                self.last_error = ""
                self.backend_status = f"RVC {version} · {name} ({self.device})"
            except Exception as e:
                self.last_error = str(e)
                self.backend_status = f"模型加载失败: {str(e)[:60]}"

    def set_config(self, cfg: dict):
        if "refVoice" in cfg and cfg["refVoice"]:
            candidate = VOICES_DIR / Path(str(cfg["refVoice"])).name
            if candidate.exists():
                self.ref_voice_path = str(candidate)
        if "modelFile" in cfg and cfg["modelFile"]:
            m_cand = MODELS_DIR / Path(str(cfg["modelFile"])).name
            if m_cand.exists():
                self.model_path = str(m_cand)
                if self.rvc_ready and self.loaded_model_path != self.model_path:
                    threading.Thread(target=self._ensure_model_loaded, args=(self.model_path,), daemon=True).start()
        if "pitchShift" in cfg:
            self.pitch_shift = max(-12.0, min(12.0, float(cfg["pitchShift"])))
        if "diffusionSteps" in cfg:
            self.diffusion_steps = max(2, min(20, int(cfg["diffusionSteps"])))
        if "latencyMode" in cfg and str(cfg["latencyMode"]) in ("ultra", "balanced", "stable"):
            self.latency_mode = str(cfg["latencyMode"])
        if "deviceMode" in cfg and str(cfg["deviceMode"]) in ("auto", "cuda", "cpu"):
            new_mode = str(cfg["deviceMode"])
            if new_mode != self.device_mode:
                threading.Thread(target=self.switch_device, args=(new_mode,), daemon=True).start()
        if "noiseGateDb" in cfg:
            self.noise_gate_db = max(-70.0, min(-10.0, float(cfg["noiseGateDb"])))
        if "mixRatio" in cfg:
            self.mix_ratio = max(0.0, min(1.0, float(cfg["mixRatio"])))

    def switch_device(self, mode: str):
        with self.lock:
            self.device_mode = mode
            target = "cuda" if (mode in ("auto", "cuda") and self.cuda_available) else "cpu"
            target_half = (target == "cuda")
            if target == self.device and target_half == self.is_half:
                return
            try:
                if self.hubert is not None:
                    self.hubert = self.hubert.to(target)
                    self.hubert = self.hubert.half() if target_half else self.hubert.float()
                if self.fcpe is not None:
                    self.fcpe = self.fcpe.to(target)
                if self.net_g is not None:
                    self.net_g = self.net_g.to(target)
                    self.net_g = self.net_g.half() if target_half else self.net_g.float()
                self.device = target
                self.is_half = target_half
                if target == "cpu" and self.torch is not None and self.cuda_available:
                    try:
                        self.torch.cuda.empty_cache()
                    except Exception:
                        pass
                if self.loaded_model_path:
                    name = Path(self.loaded_model_path).stem
                    self.backend_status = f"RVC {self.version} · {name} ({self.device})"
                elif self.rvc_ready:
                    self.backend_status = f"RVC 引擎就绪 ({self.device})"
            except Exception as e:
                self.last_error = f"切换设备失败: {str(e)[:60]}"

    def block_sec(self) -> float:
        if self.device == "cuda":
            return {"ultra": 0.18, "balanced": 0.32, "stable": 0.48}.get(self.latency_mode, 0.32)
        return {"ultra": 0.36, "balanced": 0.64, "stable": 0.80}.get(self.latency_mode, 0.64)

    def convert_window(self, window_f32: np.ndarray, block_len: int, sample_rate: int) -> np.ndarray:
        """Run real RVC v2/v1 inference on [context + block] and return converted block_len samples at sample_rate."""
        t0 = time.perf_counter()
        block_only = window_f32[-block_len:]

        # 1. Smart Noise Gate
        rms = float(np.sqrt(np.mean(block_only * block_only) + 1e-12))
        db = 20.0 * np.log10(rms + 1e-12)
        if db < self.noise_gate_db:
            self.last_latency_ms = (time.perf_counter() - t0) * 1000.0
            return np.zeros(block_len, dtype=np.float32)

        # Ensure model is loaded if selected
        if self.rvc_ready and self.model_path and self.loaded_model_path != self.model_path:
            self._ensure_model_loaded(self.model_path)

        with self.lock:
            net_g = self.net_g
            hubert = self.hubert
            fcpe = self.fcpe
            tgt_sr = self.tgt_sr
            if_f0 = self.if_f0
            version = self.version
            device = self.device
            is_half = self.is_half
            torch = self.torch
            F = self.F

        if net_g is None or hubert is None or fcpe is None or torch is None:
            # Base or .pth model still initializing — return gentle passthrough
            self.last_latency_ms = (time.perf_counter() - t0) * 1000.0
            return block_only

        try:
            # 2. Resample input window -> 16 kHz for ContentVec & FCPE
            g = math.gcd(16000, int(sample_rate))
            wav16 = resample_poly(window_f32, 16000 // g, int(sample_rate) // g).astype(np.float32)

            with self.lock:
                net_g = self.net_g
                hubert = self.hubert
                fcpe = self.fcpe
                device = self.device
                is_half = self.is_half
                if net_g is None or hubert is None or fcpe is None or torch is None:
                    self.last_latency_ms = (time.perf_counter() - t0) * 1000.0
                    return block_only
                with torch.no_grad():
                    wav_t = torch.from_numpy(wav16).unsqueeze(0).to(device)
                    hubert_in = wav_t.half() if is_half else wav_t
                    feats = hubert(hubert_in, output_hidden_states=True).last_hidden_state
                    if version == "v1" and feats.shape[-1] == 768:
                        feats = feats[:, :, :256]
                    feats = F.interpolate(feats.permute(0, 2, 1), scale_factor=2, mode="nearest").permute(0, 2, 1)
                    p_len = feats.shape[1]
                    p_len_t = torch.tensor([p_len], dtype=torch.long, device=device)
                    sid = torch.tensor([0], dtype=torch.long, device=device)

                    if if_f0 == 1:
                        f0 = fcpe.infer(
                            wav_t.float().unsqueeze(-1),
                            sr=16000,
                            decoder_mode="local_argmax",
                            threshold=0.006,
                            f0_min=50,
                            f0_max=1100,
                            interp_uv=False,
                        ).squeeze(0).squeeze(-1)
                        f0 = f0 * (2.0 ** (self.pitch_shift / 12.0))
                        if f0.shape[0] < p_len:
                            f0 = F.pad(f0, (0, p_len - f0.shape[0]))
                        else:
                            f0 = f0[:p_len]

                        f0_min, f0_max = 50.0, 1100.0
                        f0_mel_min = 1127.0 * math.log(1.0 + f0_min / 700.0)
                        f0_mel_max = 1127.0 * math.log(1.0 + f0_max / 700.0)
                        f0_mel = 1127.0 * torch.log(1.0 + f0 / 700.0)
                        f0_mel_scaled = torch.where(
                            f0_mel > 0,
                            (f0_mel - f0_mel_min) * 254.0 / (f0_mel_max - f0_mel_min) + 1.0,
                            torch.zeros_like(f0_mel),
                        )
                        f0_mel_scaled = torch.where(f0_mel_scaled <= 1.0, torch.ones_like(f0_mel_scaled), f0_mel_scaled)
                        f0_mel_scaled = torch.where(f0_mel_scaled > 255.0, torch.full_like(f0_mel_scaled, 255.0), f0_mel_scaled)
                        pitch = torch.round(f0_mel_scaled).long().unsqueeze(0)
                        pitchf = f0.float().unsqueeze(0)
                        audio_out = net_g.infer(feats, p_len_t, pitch, pitchf, sid)[0][0, 0].float().cpu().numpy()
                    else:
                        audio_out = net_g.infer(feats, p_len_t, sid)[0][0, 0].float().cpu().numpy()

            # 3. Resample tgt_sr -> sample_rate if needed
            if tgt_sr != sample_rate:
                g2 = math.gcd(int(sample_rate), int(tgt_sr))
                audio_out = resample_poly(audio_out, int(sample_rate) // g2, int(tgt_sr) // g2).astype(np.float32)

            # 4. Extract tail block_len samples (discarding left warm-up context)
            if len(audio_out) >= block_len:
                out_block = audio_out[-block_len:]
            else:
                out_block = np.pad(audio_out, (0, block_len - len(audio_out)))

            dt = (time.perf_counter() - t0) * 1000.0
            self.last_latency_ms = dt
            name = Path(self.loaded_model_path).name if self.loaded_model_path else ""
            self.backend_status = f"RVC {version} · {name} · {dt:.0f}ms ({device})"
            return out_block
        except Exception as e:
            self.last_error = str(e)
            self.last_latency_ms = (time.perf_counter() - t0) * 1000.0
            return block_only


engine = RVCRealtimeEngine()


@app.get("/health")
async def health():
    return {
        "ok": True,
        "backend": engine.backend_status,
        "device": engine.device,
        "cudaAvailable": engine.cuda_available,
        "deviceMode": engine.device_mode,
        "rvcReady": engine.rvc_ready,
        "refVoice": Path(engine.ref_voice_path).name if engine.ref_voice_path else "",
        "modelFile": Path(engine.model_path).name if engine.model_path else "",
        "loadedModel": Path(engine.loaded_model_path).name if engine.loaded_model_path else "",
        "latencyMs": round(engine.last_latency_ms, 1),
        "blockMs": int(round(engine.block_sec() * 1000)),
        "latencyMode": engine.latency_mode,
        "lastError": engine.last_error,
    }


@app.post("/config")
async def update_config(cfg: dict):
    engine.set_config(cfg)
    return {
        "ok": True,
        "refVoice": Path(engine.ref_voice_path).name if engine.ref_voice_path else "",
        "modelFile": Path(engine.model_path).name if engine.model_path else "",
        "pitchShift": engine.pitch_shift,
        "diffusionSteps": engine.diffusion_steps,
        "noiseGateDb": engine.noise_gate_db,
    }


@app.websocket("/ws/convert")
async def ws_convert(ws: WebSocket):
    await ws.accept()
    rate = int(ws.query_params.get("rate", "48000"))
    # Rolling block & context sizes (dynamically adjustable via latencyMode: ultra / balanced / stable)
    ctx_sec = 0.24
    fade_sec = 0.03

    block_len = max(2048, int(rate * engine.block_sec()))
    ctx_len = int(rate * ctx_sec)
    fade_len = int(rate * fade_sec)

    pending = np.zeros(0, dtype=np.float32)
    history = np.zeros(ctx_len, dtype=np.float32)
    prev_tail = np.zeros(fade_len, dtype=np.float32)
    fade_in = np.linspace(0.0, 1.0, fade_len, dtype=np.float32)
    fade_out = 1.0 - fade_in

    try:
        while True:
            msg = await ws.receive()
            if msg.get("text"):
                try:
                    data = json.loads(msg["text"])
                    engine.set_config(data)
                    block_len = max(2048, int(rate * engine.block_sec()))
                except Exception:
                    pass
            elif msg.get("bytes"):
                chunk = np.frombuffer(msg["bytes"], dtype=np.int16).astype(np.float32) / 32768.0
                pending = np.concatenate([pending, chunk])
                # Drop stale backlog on slow CPU so latency & CPU load never spiral out of control
                if len(pending) > block_len * 2:
                    pending = pending[-block_len:]

                if len(pending) >= block_len:
                    blk = pending[:block_len]
                    pending = pending[block_len:]
                    window = np.concatenate([history, blk])
                    history = window[-ctx_len:]

                    # Run neural inference off the event loop so /health stays responsive
                    converted = await asyncio.to_thread(engine.convert_window, window, block_len, rate)

                    # Crossfade boundary to eliminate clicks between chunks
                    if fade_len > 0 and len(converted) > fade_len:
                        converted = converted.copy()
                        converted[:fade_len] = converted[:fade_len] * fade_in + prev_tail * fade_out
                        prev_tail = converted[-fade_len:].copy()

                    # Soft limiter for clean virtual mic output
                    out = np.tanh(converted * 1.15)
                    out_i16 = np.clip(out * 32767.0, -32768, 32767).astype(np.int16)
                    await ws.send_bytes(out_i16.tobytes())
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
scipy>=1.11.0
transformers>=4.40.0
safetensors>=0.4.0
torchfcpe>=0.0.4
`
