"""Minimal TEI-compatible reranker server using ONNX Runtime for fast CPU inference.

Serves POST /rerank with {"query": str, "texts": [str], "raw_scores": bool, "truncate": bool}
returning [{"index": int, "score": float}, ...].
Compatible with RAGFlow's HuggingfaceRerank client.
"""

import os
import json
import threading
from http.server import HTTPServer, BaseHTTPRequestHandler
from socketserver import ThreadingMixIn

import numpy as np
import onnxruntime as ort
from transformers import AutoTokenizer

MODEL_NAME = os.getenv("MODEL_NAME", "BAAI/bge-reranker-v2-m3")
PORT = int(os.getenv("PORT", "8080"))
MAX_LENGTH = int(os.getenv("MAX_LENGTH", "256"))

TOKENIZER_PATH = os.getenv("TOKENIZER_PATH", "/app/tokenizer")
print(f"Loading tokenizer from: {TOKENIZER_PATH}")
tokenizer = AutoTokenizer.from_pretrained(TOKENIZER_PATH)

onnx_path = os.path.join("/app/onnx_model", "model.onnx")
sess_opts = ort.SessionOptions()
sess_opts.inter_op_num_threads = int(os.getenv("ORT_INTER_THREADS", "2"))
sess_opts.intra_op_num_threads = int(os.getenv("ORT_INTRA_THREADS", "4"))
sess_opts.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL

print(f"Loading ONNX model from {onnx_path}")
session = ort.InferenceSession(onnx_path, sess_opts, providers=["CPUExecutionProvider"])
predict_lock = threading.Lock()
print(f"ONNX reranker loaded. Listening on port {PORT}")


def sigmoid(x):
    return 1.0 / (1.0 + np.exp(-x))


def rerank(query: str, texts: list[str]) -> list[float]:
    pairs = [(query, t) for t in texts]
    encoded = tokenizer(
        pairs,
        padding=True,
        truncation=True,
        max_length=MAX_LENGTH,
        return_tensors="np",
    )
    feed = {
        "input_ids": encoded["input_ids"].astype(np.int64),
        "attention_mask": encoded["attention_mask"].astype(np.int64),
    }
    if "token_type_ids" in encoded:
        feed["token_type_ids"] = encoded["token_type_ids"].astype(np.int64)
    with predict_lock:
        logits = session.run(None, feed)[0]
    scores = sigmoid(logits.flatten()).tolist()
    return scores


class ThreadedHTTPServer(ThreadingMixIn, HTTPServer):
    daemon_threads = True


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path == "/rerank":
            length = int(self.headers.get("Content-Length", 0))
            body = json.loads(self.rfile.read(length))
            query = body.get("query", "")
            texts = body.get("texts", [])

            if not query or not texts:
                self.send_response(400)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(json.dumps({"error": "query and texts required"}).encode())
                return

            scores = rerank(query, texts)
            results = [{"index": i, "score": float(s)} for i, s in enumerate(scores)]
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(results).encode())
        else:
            self.send_response(404)
            self.end_headers()

    def do_GET(self):
        if self.path == "/health":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(b'{"status":"ok"}')
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, format, *args):
        pass


ThreadedHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
