"""
Speaker diarization service — pyannote-based batch + streaming endpoints.

Batch:     POST /diarize   — full-file speaker diarization
Streaming: POST /identify  — per-segment speaker identification
Cleanup:   DELETE /sessions/{session_id}

Requires HF_TOKEN env var for gated model access.
"""

import io
import logging
import os
import time
from collections import defaultdict
from typing import Optional

import numpy as np
import torch
import uvicorn
from fastapi import FastAPI, File, Form, UploadFile
from fastapi.responses import JSONResponse

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
logger = logging.getLogger("diarization-worker")

app = FastAPI(title="Diarization Worker")

HF_TOKEN = os.environ.get("HF_TOKEN", "")
DEVICE = "mps" if torch.backends.mps.is_available() else ("cuda" if torch.cuda.is_available() else "cpu")

# Lazy-loaded models
_batch_pipeline = None
_embedding_model = None


def get_batch_pipeline():
    global _batch_pipeline
    if _batch_pipeline is None:
        from pyannote.audio import Pipeline

        logger.info("Loading pyannote/speaker-diarization-3.1 pipeline on %s...", DEVICE)
        _batch_pipeline = Pipeline.from_pretrained(
            "pyannote/speaker-diarization-3.1",
            token=HF_TOKEN,
        )
        _batch_pipeline.to(torch.device(DEVICE))
        logger.info("Batch pipeline loaded")
    return _batch_pipeline


def get_embedding_model():
    global _embedding_model
    if _embedding_model is None:
        from pyannote.audio import Model, Inference

        logger.info("Loading wespeaker-voxceleb-resnet34-LM embedding model on %s...", DEVICE)
        model = Model.from_pretrained(
            "pyannote/wespeaker-voxceleb-resnet34-LM",
            token=HF_TOKEN,
        )
        _embedding_model = Inference(model, window="whole", device=torch.device(DEVICE))
        logger.info("Embedding model loaded")
    return _embedding_model


def load_wav_bytes(wav_bytes: bytes, target_sr: int = 16000) -> np.ndarray:
    """Load WAV bytes into float32 numpy array."""
    import wave

    with wave.open(io.BytesIO(wav_bytes), "rb") as wf:
        sr = wf.getframerate()
        n_channels = wf.getnchannels()
        sampwidth = wf.getsampwidth()
        frames = wf.readframes(wf.getnframes())

    if sampwidth == 2:
        samples = np.frombuffer(frames, dtype=np.int16).astype(np.float32) / 32768.0
    elif sampwidth == 4:
        samples = np.frombuffer(frames, dtype=np.int32).astype(np.float32) / 2147483648.0
    else:
        samples = np.frombuffer(frames, dtype=np.uint8).astype(np.float32) / 128.0 - 1.0

    if n_channels > 1:
        samples = samples.reshape(-1, n_channels).mean(axis=1)

    if sr != target_sr:
        duration = len(samples) / sr
        n_out = int(duration * target_sr)
        indices = np.linspace(0, len(samples) - 1, n_out).astype(int)
        samples = samples[indices]

    return samples


# ---- Streaming session state ----

class StreamingSession:
    def __init__(self):
        self.speakers: dict[str, np.ndarray] = {}
        self.speaker_count: int = 0
        self.similarity_threshold: float = 0.55
        self.max_speakers: int = 10
        self.created_at: float = time.time()

    def identify(self, embedding: np.ndarray) -> tuple[str, float]:
        best_speaker = None
        best_sim = -1.0

        for speaker_id, stored_emb in self.speakers.items():
            sim = float(np.dot(embedding, stored_emb))
            if sim > best_sim:
                best_sim = sim
                best_speaker = speaker_id

        if best_sim >= self.similarity_threshold and best_speaker is not None:
            self.speakers[best_speaker] = self.speakers[best_speaker] * 0.9 + embedding * 0.1
            self.speakers[best_speaker] /= np.linalg.norm(self.speakers[best_speaker])
            return best_speaker, best_sim

        if len(self.speakers) >= self.max_speakers and best_speaker is not None:
            return best_speaker, best_sim

        speaker_id = f"SPEAKER_{self.speaker_count:02d}"
        self.speaker_count += 1
        self.speakers[speaker_id] = embedding
        return speaker_id, 1.0


_sessions: dict[str, StreamingSession] = {}


# ---- Endpoints ----

@app.post("/diarize")
async def diarize(
    file: UploadFile = File(...),
    num_speakers: Optional[int] = Form(None),
    min_speakers: Optional[int] = Form(None),
    max_speakers: Optional[int] = Form(None),
):
    """Batch diarization — full audio file."""
    start = time.time()
    wav_bytes = await file.read()

    if len(wav_bytes) < 100:
        return JSONResponse({"segments": [], "speaker_count": 0, "processing_ms": 0})

    try:
        audio_np = load_wav_bytes(wav_bytes)
    except Exception as e:
        return JSONResponse({"error": f"Failed to load audio: {e}"}, status_code=400)

    if len(audio_np) < 16000 * 0.5:
        return JSONResponse({"segments": [], "speaker_count": 0, "processing_ms": 0})

    pipeline = get_batch_pipeline()

    waveform = torch.tensor(audio_np, dtype=torch.float32).unsqueeze(0)
    audio_input = {"waveform": waveform, "sample_rate": 16000}

    kwargs = {}
    if num_speakers is not None:
        kwargs["num_speakers"] = num_speakers
    if min_speakers is not None:
        kwargs["min_speakers"] = min_speakers
    if max_speakers is not None:
        kwargs["max_speakers"] = max_speakers

    logger.info("Batch diarize: %.1fs audio, params=%s", len(audio_np) / 16000, kwargs)
    result = pipeline(audio_input, **kwargs)

    if hasattr(result, 'itertracks'):
        diarization = result
    elif hasattr(result, 'speaker_diarization'):
        diarization = result.speaker_diarization
    else:
        diarization = result

    segments = []
    speakers_seen = set()
    for turn, _, speaker in diarization.itertracks(yield_label=True):
        speakers_seen.add(speaker)
        segments.append({
            "speaker_id": speaker,
            "start_ms": int(turn.start * 1000),
            "end_ms": int(turn.end * 1000),
            "confidence": 0.85,
        })

    elapsed_ms = int((time.time() - start) * 1000)
    logger.info("Batch diarize done: %d segments, %d speakers, %dms", len(segments), len(speakers_seen), elapsed_ms)

    return {
        "segments": segments,
        "speaker_count": len(speakers_seen),
        "processing_ms": elapsed_ms,
    }


@app.post("/identify")
async def identify(
    file: UploadFile = File(...),
    session_id: str = Form(...),
):
    """Streaming speaker identification — one segment at a time."""
    wav_bytes = await file.read()

    if len(wav_bytes) < 100:
        return JSONResponse({"speaker_id": "", "confidence": 0.0})

    try:
        audio_np = load_wav_bytes(wav_bytes)
    except Exception as e:
        return JSONResponse({"error": f"Failed to load audio: {e}"}, status_code=400)

    min_samples = int(16000 * 0.3)
    if len(audio_np) < min_samples:
        return JSONResponse({"speaker_id": "", "confidence": 0.0})

    model = get_embedding_model()
    waveform_input = {
        "waveform": torch.tensor(audio_np, dtype=torch.float32).unsqueeze(0),
        "sample_rate": 16000,
    }
    embedding = model(waveform_input)
    embedding = embedding / np.linalg.norm(embedding)

    if session_id not in _sessions:
        _sessions[session_id] = StreamingSession()

    session = _sessions[session_id]
    speaker_id, confidence = session.identify(embedding)

    return {"speaker_id": speaker_id, "confidence": round(confidence, 3)}


@app.delete("/sessions/{session_id}")
async def delete_session(session_id: str):
    """Clean up streaming session state."""
    if session_id in _sessions:
        del _sessions[session_id]
        return {"status": "deleted"}
    return {"status": "not_found"}


@app.get("/health")
async def health():
    return {"status": "ok", "device": DEVICE}


if __name__ == "__main__":
    port = int(os.environ.get("PORT", "8089"))
    logger.info("Starting diarization worker on :%d (device=%s)", port, DEVICE)
    uvicorn.run(app, host="0.0.0.0", port=port)
