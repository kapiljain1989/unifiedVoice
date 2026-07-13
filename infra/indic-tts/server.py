"""Indic TTS inference server.

Wraps AI4Bharat Indic-TTS (FastPitch + HiFi-GAN) with auto device detection,
optional ONNX Runtime acceleration, and Prometheus metrics.
"""

import io
import os
import time
import wave
import struct
import logging
import subprocess
from contextlib import asynccontextmanager
from typing import Optional

import numpy as np
from fastapi import FastAPI
from fastapi.responses import JSONResponse, StreamingResponse
from pydantic import BaseModel
from prometheus_client import (
    Counter,
    Gauge,
    Histogram,
    generate_latest,
    CONTENT_TYPE_LATEST,
)
from starlette.responses import Response

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
logger = logging.getLogger("indic-tts")

SUPPORTED_LANGUAGES = {
    "hi": "Hindi",
    "bn": "Bengali",
    "ta": "Tamil",
    "te": "Telugu",
    "kn": "Kannada",
    "ml": "Malayalam",
    "mr": "Marathi",
    "gu": "Gujarati",
    "pa": "Punjabi",
}

VOICES_PER_LANGUAGE = {
    "hi": [
        {"id": "hi-female", "name": "Hindi Female", "gender": "female"},
        {"id": "hi-male", "name": "Hindi Male", "gender": "male"},
    ],
    "bn": [
        {"id": "bn-female", "name": "Bengali Female", "gender": "female"},
        {"id": "bn-male", "name": "Bengali Male", "gender": "male"},
    ],
    "ta": [
        {"id": "ta-female", "name": "Tamil Female", "gender": "female"},
        {"id": "ta-male", "name": "Tamil Male", "gender": "male"},
    ],
    "te": [
        {"id": "te-female", "name": "Telugu Female", "gender": "female"},
        {"id": "te-male", "name": "Telugu Male", "gender": "male"},
    ],
    "kn": [
        {"id": "kn-female", "name": "Kannada Female", "gender": "female"},
        {"id": "kn-male", "name": "Kannada Male", "gender": "male"},
    ],
    "ml": [
        {"id": "ml-female", "name": "Malayalam Female", "gender": "female"},
        {"id": "ml-male", "name": "Malayalam Male", "gender": "male"},
    ],
    "mr": [
        {"id": "mr-female", "name": "Marathi Female", "gender": "female"},
        {"id": "mr-male", "name": "Marathi Male", "gender": "male"},
    ],
    "gu": [
        {"id": "gu-female", "name": "Gujarati Female", "gender": "female"},
        {"id": "gu-male", "name": "Gujarati Male", "gender": "male"},
    ],
    "pa": [
        {"id": "pa-female", "name": "Punjabi Female", "gender": "female"},
        {"id": "pa-male", "name": "Punjabi Male", "gender": "male"},
    ],
}

METRIC_BUCKETS = (0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0, 30.0, 60.0)

requests_total = Counter(
    "indic_tts_requests_total",
    "Total synthesis requests",
    ["language", "status"],
)
request_duration = Histogram(
    "indic_tts_request_duration_seconds",
    "End-to-end request latency",
    ["language", "runtime"],
    buckets=METRIC_BUCKETS,
)
inference_duration = Histogram(
    "indic_tts_inference_duration_seconds",
    "Pure model inference time",
    buckets=METRIC_BUCKETS,
)
characters_total = Counter(
    "indic_tts_characters_total",
    "Total characters synthesized",
    ["language"],
)
audio_duration_hist = Histogram(
    "indic_tts_audio_duration_seconds",
    "Duration of generated audio",
    buckets=(0.5, 1.0, 2.0, 5.0, 10.0, 30.0, 60.0),
)
model_load_time_gauge = Gauge(
    "indic_tts_model_load_seconds",
    "Time taken to load model at startup",
)
active_requests = Gauge(
    "indic_tts_active_requests",
    "Currently in-flight requests",
)

SAMPLE_RATE = 22050


def detect_device() -> str:
    import torch
    configured = os.getenv("DEVICE", "auto").lower()
    if configured != "auto":
        return configured
    if torch.cuda.is_available():
        return "cuda"
    if hasattr(torch.backends, "mps") and torch.backends.mps.is_available():
        return "mps"
    return "cpu"


class TTSModelManager:
    def __init__(self):
        self.synthesizers = {}
        self.device: str = "cpu"
        self.runtime: str = "coqui"
        self.ready: bool = False
        self.loaded_languages: list = []

    def load(self):
        start = time.time()
        self.device = detect_device()
        use_onnx = os.getenv("USE_ONNX", "true").lower() == "true"
        languages = os.getenv("LANGUAGES", "hi").split(",")
        models_dir = os.getenv("MODELS_DIR", "/models")

        for lang in languages:
            lang = lang.strip()
            if lang not in SUPPORTED_LANGUAGES:
                logger.warning(f"Skipping unsupported language: {lang}")
                continue

            lang_dir = os.path.join(models_dir, lang)
            if not os.path.exists(lang_dir):
                logger.warning(f"Model directory not found for {lang}: {lang_dir}")
                continue

            try:
                if use_onnx:
                    try:
                        self._load_onnx(lang, lang_dir)
                        self.runtime = "onnx"
                        self.loaded_languages.append(lang)
                        continue
                    except Exception as e:
                        logger.warning(f"ONNX load failed for {lang}, falling back to Coqui: {e}")

                self._load_coqui(lang, lang_dir)
                self.loaded_languages.append(lang)
            except Exception as e:
                logger.error(f"Failed to load model for {lang}: {e}")

        elapsed = time.time() - start
        model_load_time_gauge.set(elapsed)
        self.ready = len(self.loaded_languages) > 0
        logger.info(
            f"Loaded {len(self.loaded_languages)} languages on {self.device} "
            f"({self.runtime}) in {elapsed:.1f}s: {self.loaded_languages}"
        )

    def _load_onnx(self, lang: str, lang_dir: str):
        import onnxruntime as ort

        fastpitch_path = os.path.join(lang_dir, "fastpitch.onnx")
        hifigan_path = os.path.join(lang_dir, "hifigan.onnx")

        if not os.path.exists(fastpitch_path) or not os.path.exists(hifigan_path):
            raise FileNotFoundError(f"ONNX models not found in {lang_dir}")

        providers_env = os.getenv("ONNX_PROVIDERS", "auto")
        if providers_env == "auto":
            available = ort.get_available_providers()
            if "CUDAExecutionProvider" in available and self.device == "cuda":
                providers = ["CUDAExecutionProvider", "CPUExecutionProvider"]
            else:
                providers = ["CPUExecutionProvider"]
        else:
            providers = [p.strip() for p in providers_env.split(",")]

        self.synthesizers[lang] = {
            "type": "onnx",
            "fastpitch": ort.InferenceSession(fastpitch_path, providers=providers),
            "hifigan": ort.InferenceSession(hifigan_path, providers=providers),
        }

    def _load_coqui(self, lang: str, lang_dir: str):
        from TTS.utils.synthesizer import Synthesizer

        model_path = os.path.join(lang_dir, "fastpitch", "best_model.pth")
        config_path = os.path.join(lang_dir, "fastpitch", "config.json")
        vocoder_path = os.path.join(lang_dir, "hifigan", "best_model.pth")
        vocoder_config = os.path.join(lang_dir, "hifigan", "config.json")
        speakers_path = os.path.join(lang_dir, "fastpitch", "speakers.pth")

        if not os.path.exists(model_path):
            model_path = os.path.join(lang_dir, "best_model.pth")
            config_path = os.path.join(lang_dir, "config.json")

        use_cuda = self.device == "cuda"
        kwargs = dict(
            tts_checkpoint=model_path,
            tts_config_path=config_path,
            vocoder_checkpoint=vocoder_path,
            vocoder_config=vocoder_config,
            use_cuda=use_cuda,
        )
        if os.path.exists(speakers_path):
            kwargs["tts_speakers_file"] = speakers_path
        synth = Synthesizer(**kwargs)
        self.synthesizers[lang] = {"type": "coqui", "synth": synth}

    def synthesize(self, text: str, language: str, speaker: str = "female"):
        if language not in self.synthesizers:
            raise ValueError(f"Language {language} not loaded. Available: {self.loaded_languages}")

        entry = self.synthesizers[language]
        t0 = time.time()

        if entry["type"] == "onnx":
            audio = self._synthesize_onnx(entry, text)
        else:
            audio = self._synthesize_coqui(entry, text, speaker)

        elapsed = time.time() - t0
        inference_duration.observe(elapsed)
        return audio, elapsed

    def _synthesize_coqui(self, entry: dict, text: str, speaker: str) -> np.ndarray:
        synth = entry["synth"]
        wav = synth.tts(text, speaker_name=speaker if synth.tts_model.num_speakers > 1 else None)
        return np.array(wav, dtype=np.float32)

    def _synthesize_onnx(self, entry: dict, text: str) -> np.ndarray:
        # Simplified ONNX inference — actual implementation depends on model's
        # input format (text tokens, phonemes, etc.)
        raise NotImplementedError("ONNX TTS inference requires model-specific tokenization")


manager = TTSModelManager()


def audio_to_wav_bytes(audio: np.ndarray, sample_rate: int = SAMPLE_RATE) -> bytes:
    buf = io.BytesIO()
    audio_int16 = np.clip(audio * 32767, -32768, 32767).astype(np.int16)
    with wave.open(buf, "wb") as wf:
        wf.setnchannels(1)
        wf.setsampwidth(2)
        wf.setframerate(sample_rate)
        wf.writeframes(audio_int16.tobytes())
    return buf.getvalue()


class SynthesizeRequest(BaseModel):
    text: str
    language: str = "hi"
    speaker: str = "female"


@asynccontextmanager
async def lifespan(app: FastAPI):
    manager.load()
    yield


app = FastAPI(title="Indic TTS", lifespan=lifespan)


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
        "loaded_languages": manager.loaded_languages,
    }


@app.get("/metrics")
async def metrics():
    return Response(content=generate_latest(), media_type=CONTENT_TYPE_LATEST)


@app.get("/voices")
async def list_voices(language: Optional[str] = None):
    voices = []
    for lang, lang_voices in VOICES_PER_LANGUAGE.items():
        if language and lang != language:
            continue
        if lang in manager.loaded_languages:
            for v in lang_voices:
                voices.append({
                    **v,
                    "language": lang,
                    "provider": "indic-tts",
                    "is_default": v["id"].endswith("-female") and lang == "hi",
                })
    return {"voices": voices}


@app.post("/synthesize")
async def synthesize(req: SynthesizeRequest):
    if not manager.ready:
        return JSONResponse(status_code=503, content={"error": "Model not ready"})

    if req.language not in SUPPORTED_LANGUAGES:
        return JSONResponse(
            status_code=400,
            content={"error": f"Unsupported language: {req.language}"},
        )

    if req.language not in manager.loaded_languages:
        return JSONResponse(
            status_code=400,
            content={"error": f"Language {req.language} not loaded. Available: {manager.loaded_languages}"},
        )

    active_requests.inc()
    start = time.time()

    try:
        text = req.text
        if len(text.strip()) < 10:
            text = text.strip() + " ."

        audio, infer_time = manager.synthesize(text, req.language, req.speaker)
        wav_bytes = audio_to_wav_bytes(audio)

        audio_duration_sec = len(audio) / SAMPLE_RATE
        audio_duration_hist.observe(audio_duration_sec)
        characters_total.labels(language=req.language).inc(len(req.text))

        elapsed = time.time() - start
        request_duration.labels(language=req.language, runtime=manager.runtime).observe(elapsed)
        requests_total.labels(language=req.language, status="success").inc()

        return StreamingResponse(
            io.BytesIO(wav_bytes),
            media_type="audio/wav",
            headers={
                "X-Audio-Duration-Ms": str(int(audio_duration_sec * 1000)),
                "X-Processing-Ms": str(int(elapsed * 1000)),
                "X-Provider": "indic-tts",
            },
        )

    except Exception as e:
        requests_total.labels(language=req.language, status="error").inc()
        logger.error(f"Synthesis error: {e}", exc_info=True)
        return JSONResponse(status_code=500, content={"error": str(e)})

    finally:
        active_requests.dec()


if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("PORT", "8201"))
    uvicorn.run(app, host="0.0.0.0", port=port)
