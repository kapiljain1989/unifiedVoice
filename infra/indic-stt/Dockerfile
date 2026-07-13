FROM python:3.11-slim AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential libsndfile1 ffmpeg && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir torch torchaudio --index-url https://download.pytorch.org/whl/cpu && \
    pip install --no-cache-dir -r requirements.txt

# HuggingFace token required — model is gated (request access at https://huggingface.co/ai4bharat/indic-conformer-600m-multilingual)
ARG HF_TOKEN

# Download model at build time (cached in image layer)
RUN python -c "from huggingface_hub import login; login(token='${HF_TOKEN}')" && \
    python -c "from transformers import AutoModel; AutoModel.from_pretrained('ai4bharat/indic-conformer-600m-multilingual', trust_remote_code=True)"

COPY export_onnx.py .
RUN python export_onnx.py || true

FROM python:3.11-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    libsndfile1 ffmpeg && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages
COPY --from=builder /usr/local/bin /usr/local/bin
COPY --from=builder /root/.cache/huggingface /app/.cache/huggingface
COPY --from=builder /models /models

COPY server.py .

ENV DEVICE=auto
ENV USE_ONNX=true
ENV ONNX_MODEL_PATH=/models/indic_conformer.onnx
ENV HF_HOME=/app/.cache/huggingface
ENV TRANSFORMERS_OFFLINE=1
ENV PORT=8200

EXPOSE 8200

RUN useradd -r -s /bin/false appuser && \
    chown -R appuser:appuser /app/.cache
USER appuser

CMD ["uvicorn", "server:app", "--host", "0.0.0.0", "--port", "8200"]
