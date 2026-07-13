FROM python:3.11-slim AS builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential libsndfile1 ffmpeg wget unzip && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir torch torchaudio --index-url https://download.pytorch.org/whl/cpu && \
    pip install --no-cache-dir -r requirements.txt

# Download Hindi model checkpoints (add more languages as needed)
# The zip contains a hi/ directory, so extract to /models/ to get /models/hi/fastpitch/ etc.
RUN mkdir -p /models && \
    wget -q https://github.com/AI4Bharat/Indic-TTS/releases/download/v1-checkpoints-release/hi.zip -O /tmp/hi.zip && \
    unzip -q /tmp/hi.zip -d /models && \
    rm /tmp/hi.zip

COPY export_onnx.py .
ENV LANGUAGES=hi
ENV MODELS_DIR=/models
RUN python export_onnx.py || true

FROM python:3.11-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    libsndfile1 ffmpeg && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages
COPY --from=builder /usr/local/bin /usr/local/bin
COPY --from=builder /models /models

# Fix relative paths in Coqui TTS config.json files to use absolute /models paths
RUN find /models -name "config.json" -exec sed -i 's|models/v1/|/models/|g' {} + && \
    find /models -name "config.json" -exec sed -i 's|output_indic_fastpitch/|/tmp/tts_cache/|g' {} +

COPY server.py .

ENV DEVICE=auto
ENV USE_ONNX=true
ENV MODELS_DIR=/models
ENV LANGUAGES=hi
ENV NUMBA_CACHE_DIR=/tmp/numba_cache
ENV MPLCONFIGDIR=/tmp/matplotlib
ENV PORT=8201

EXPOSE 8201

RUN useradd -r -s /bin/false appuser && \
    mkdir -p /tmp/numba_cache /tmp/matplotlib && \
    chown -R appuser:appuser /tmp/numba_cache /tmp/matplotlib
USER appuser

CMD ["uvicorn", "server:app", "--host", "0.0.0.0", "--port", "8201"]
