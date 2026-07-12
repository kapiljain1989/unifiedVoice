FROM python:3.11-slim AS exporter

RUN pip install --no-cache-dir \
    torch==2.5.1 \
    transformers==4.46.3 \
    optimum[onnxruntime]==1.23.3 \
    onnxruntime==1.20.1

RUN python -c "\
from optimum.onnxruntime import ORTModelForSequenceClassification; \
print('Exporting to ONNX...'); \
model = ORTModelForSequenceClassification.from_pretrained('BAAI/bge-reranker-v2-m3', export=True); \
model.save_pretrained('/export/onnx_model'); \
print('Export complete!')"

RUN python -c "\
from transformers import AutoTokenizer; \
AutoTokenizer.from_pretrained('BAAI/bge-reranker-v2-m3').save_pretrained('/export/tokenizer')"

# --- Runtime stage ---
FROM python:3.11-slim

RUN pip install --no-cache-dir \
    transformers==4.46.3 \
    onnxruntime==1.20.1 \
    numpy

WORKDIR /app

COPY --from=exporter /export/onnx_model /app/onnx_model
COPY --from=exporter /export/tokenizer /app/tokenizer
COPY server.py .

EXPOSE 8080
CMD ["python", "server.py"]
