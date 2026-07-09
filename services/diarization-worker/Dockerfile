FROM python:3.11-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    ffmpeg libsndfile1 && \
    rm -rf /var/lib/apt/lists/*

COPY services/diarization-worker/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY services/diarization-worker/server.py .

EXPOSE 8089

CMD ["python", "server.py"]
