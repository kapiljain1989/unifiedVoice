"""Minimal TEI-compatible embedding server using sentence-transformers.

Serves POST /embed with {"inputs": [...]} returning [[float, ...], ...].
Compatible with RAGFlow's HuggingFaceEmbed / BuiltinEmbed.
"""

import os
import json
import threading
from http.server import HTTPServer, BaseHTTPRequestHandler
from socketserver import ThreadingMixIn
from sentence_transformers import SentenceTransformer

MODEL_NAME = os.getenv("MODEL_NAME", "BAAI/bge-small-en-v1.5")
PORT = int(os.getenv("PORT", "8080"))

BATCH_SIZE = int(os.getenv("BATCH_SIZE", "256"))

print(f"Loading model: {MODEL_NAME}")
model = SentenceTransformer(MODEL_NAME)
encode_lock = threading.Lock()
print(f"Model loaded. Listening on port {PORT}")


class ThreadedHTTPServer(ThreadingMixIn, HTTPServer):
    daemon_threads = True


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path == "/embed":
            length = int(self.headers.get("Content-Length", 0))
            body = json.loads(self.rfile.read(length))
            inputs = body.get("inputs", [])
            if isinstance(inputs, str):
                inputs = [inputs]
            all_embeddings = []
            with encode_lock:
                for i in range(0, len(inputs), BATCH_SIZE):
                    batch = inputs[i : i + BATCH_SIZE]
                    emb = model.encode(batch, normalize_embeddings=True)
                    all_embeddings.extend(emb.tolist())
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps(all_embeddings).encode())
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
