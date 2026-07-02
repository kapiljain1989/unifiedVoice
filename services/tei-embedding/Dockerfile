FROM python:3.11-slim
RUN pip install --no-cache-dir sentence-transformers==3.3.1
WORKDIR /app
COPY server.py .
RUN python -c "from sentence_transformers import SentenceTransformer; SentenceTransformer('BAAI/bge-small-en-v1.5')"
EXPOSE 8080
CMD ["python", "server.py"]
