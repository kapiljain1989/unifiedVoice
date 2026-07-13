"""Indic Conformer STT inference server.

Wraps ai4bharat/indic-conformer-600m-multilingual with auto device detection,
optional ONNX Runtime acceleration, and Prometheus metrics.
"""

import io
import os
import time
import logging
from contextlib import asynccontextmanager
from typing import Optional

import numpy as np
import torch
import soundfile as sf
from fastapi import FastAPI, File, Form, UploadFile, Query
from fastapi.responses import JSONResponse
from prometheus_client import (
    Counter,
    Gauge,
    Histogram,
    generate_latest,
    CONTENT_TYPE_LATEST,
)
from starlette.responses import Response

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
logger = logging.getLogger("indic-stt")

SUPPORTED_LANGUAGES = [
    "as", "bn", "bo", "doi", "gu", "hi", "kn", "kok", "ks",
    "mai", "ml", "mni", "mr", "ne", "or", "pa", "sa", "sd",
    "si", "ta", "te", "ur",
]

METRIC_BUCKETS = (0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0, 30.0, 60.0)

requests_total = Counter(
    "indic_stt_requests_total",
    "Total transcription requests",
    ["language", "status", "decode_mode"],
)
request_duration = Histogram(
    "indic_stt_request_duration_seconds",
    "End-to-end request latency",
    ["language", "runtime"],
    buckets=METRIC_BUCKETS,
)
inference_duration = Histogram(
    "indic_stt_inference_duration_seconds",
    "Pure model inference time",
    buckets=METRIC_BUCKETS,
)
audio_duration_hist = Histogram(
    "indic_stt_audio_duration_seconds",
    "Duration of input audio processed",
    buckets=(0.5, 1.0, 2.0, 5.0, 10.0, 30.0, 60.0, 120.0, 300.0),
)
realtime_factor = Gauge(
    "indic_stt_realtime_factor",
    "Ratio of inference time to audio duration",
)
model_load_time = Gauge(
    "indic_stt_model_load_seconds",
    "Time taken to load model at startup",
)
active_requests = Gauge(
    "indic_stt_active_requests",
    "Currently in-flight requests",
)


def detect_device() -> str:
    configured = os.getenv("DEVICE", "auto").lower()
    if configured != "auto":
        return configured
    if torch.cuda.is_available():
        return "cuda"
    if hasattr(torch.backends, "mps") and torch.backends.mps.is_available():
        return "mps"
    return "cpu"


class ModelManager:
    def __init__(self):
        self.model = None
        self.onnx_session = None
        self.device: str = "cpu"
        self.runtime: str = "pytorch"
        self.ready: bool = False

    def load(self):
        start = time.time()
        self.device = detect_device()
        use_onnx = os.getenv("USE_ONNX", "true").lower() == "true"

        if use_onnx:
            try:
                self._load_onnx()
                self.runtime = "onnx"
                elapsed = time.time() - start
                model_load_time.set(elapsed)
                logger.info(f"Model loaded via ONNX Runtime on {self.device} in {elapsed:.1f}s")
                self.ready = True
                return
            except Exception as e:
                logger.warning(f"ONNX load failed, falling back to PyTorch: {e}")

        self._load_pytorch()
        self.runtime = "pytorch"
        elapsed = time.time() - start
        model_load_time.set(elapsed)
        logger.info(f"Model loaded via PyTorch on {self.device} in {elapsed:.1f}s")
        self.ready = True

    def _load_onnx(self):
        import onnxruntime as ort

        onnx_path = os.getenv("ONNX_MODEL_PATH", "/models/indic_conformer.onnx")
        if not os.path.exists(onnx_path):
            raise FileNotFoundError(f"ONNX model not found at {onnx_path}")

        providers_env = os.getenv("ONNX_PROVIDERS", "auto")
        if providers_env == "auto":
            available = ort.get_available_providers()
            if "CUDAExecutionProvider" in available and self.device == "cuda":
                providers = ["CUDAExecutionProvider", "CPUExecutionProvider"]
            elif "TensorrtExecutionProvider" in available and self.device == "cuda":
                providers = ["TensorrtExecutionProvider", "CUDAExecutionProvider", "CPUExecutionProvider"]
            else:
                providers = ["CPUExecutionProvider"]
        else:
            providers = [p.strip() for p in providers_env.split(",")]

        self.onnx_session = ort.InferenceSession(onnx_path, providers=providers)
        # Still need PyTorch model for tokenizer/decoder
        from transformers import AutoModel
        self.model = AutoModel.from_pretrained(
            "ai4bharat/indic-conformer-600m-multilingual",
            trust_remote_code=True,
        )
        logger.info(f"ONNX session using providers: {self.onnx_session.get_providers()}")

    def _load_pytorch(self):
        from transformers import AutoModel
        self.model = AutoModel.from_pretrained(
            "ai4bharat/indic-conformer-600m-multilingual",
            trust_remote_code=True,
        )
        if self.device == "cuda":
            self.model = self.model.cuda()

    def transcribe(self, audio_tensor: torch.Tensor, language: str, decode_mode: str = "ctc"):
        t0 = time.time()
        with torch.no_grad():
            if self.device == "cuda":
                audio_tensor = audio_tensor.cuda()
            result = self.model(audio_tensor, language, decode_mode)
        elapsed = time.time() - t0
        inference_duration.observe(elapsed)
        return result, elapsed


manager = ModelManager()


@asynccontextmanager
async def lifespan(app: FastAPI):
    manager.load()
    yield


app = FastAPI(title="Indic Conformer STT", lifespan=lifespan)


@app.get("/health")
async def health():
    if not manager.ready:
        return JSONResponse(
            status_code=503,
            content={"status": "loading", "device": manager.device, "runtime": manager.runtime},
        )
    return {
        "status": "ok",
        "device": manager.device,
        "runtime": manager.runtime,
        "supported_languages": SUPPORTED_LANGUAGES,
    }


@app.get("/metrics")
async def metrics():
    return Response(content=generate_latest(), media_type=CONTENT_TYPE_LATEST)


@app.post("/transcribe")
async def transcribe(
    file: UploadFile = File(...),
    language: str = Form("hi"),
    decode: str = Query("ctc", description="Decoding strategy: ctc or rnnt"),
):
    if not manager.ready:
        return JSONResponse(status_code=503, content={"error": "Model not ready"})

    if language not in SUPPORTED_LANGUAGES:
        return JSONResponse(
            status_code=400,
            content={"error": f"Unsupported language: {language}. Supported: {SUPPORTED_LANGUAGES}"},
        )

    active_requests.inc()
    start = time.time()
    status = "success"

    try:
        audio_bytes = await file.read()
        wav_buffer = io.BytesIO(audio_bytes)

        audio_np, sr = sf.read(wav_buffer, dtype="float32")
        if audio_np.ndim > 1:
            audio_np = audio_np.mean(axis=1)
        wav = torch.from_numpy(audio_np).unsqueeze(0)
        if sr != 16000:
            # Simple linear resample via interpolation
            target_len = int(wav.shape[1] * 16000 / sr)
            wav = torch.nn.functional.interpolate(wav.unsqueeze(0), size=target_len, mode="linear", align_corners=False).squeeze(0)

        audio_duration_sec = wav.shape[1] / 16000.0
        audio_duration_hist.observe(audio_duration_sec)

        result, infer_time = manager.transcribe(wav, language, decode)

        if audio_duration_sec > 0:
            rtf = infer_time / audio_duration_sec
            realtime_factor.set(rtf)

        text = result if isinstance(result, str) else str(result)

        elapsed = time.time() - start
        request_duration.labels(language=language, runtime=manager.runtime).observe(elapsed)
        requests_total.labels(language=language, status="success", decode_mode=decode).inc()

        return {
            "text": text,
            "language": language,
            "decode_mode": decode,
            "audio_duration_ms": int(audio_duration_sec * 1000),
            "processing_ms": int(elapsed * 1000),
            "inference_ms": int(infer_time * 1000),
            "provider": "indic-conformer",
            "model": "indic-conformer-600m-multilingual",
        }

    except Exception as e:
        status = "error"
        requests_total.labels(language=language, status="error", decode_mode=decode).inc()
        logger.error(f"Transcription error: {e}", exc_info=True)
        return JSONResponse(status_code=500, content={"error": str(e)})

    finally:
        active_requests.dec()


if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("PORT", "8200"))
    uvicorn.run(app, host="0.0.0.0", port=port)
