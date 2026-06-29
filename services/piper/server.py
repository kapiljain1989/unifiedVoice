import io
import wave
from flask import Flask, request, Response
from piper import PiperVoice

app = Flask(__name__)

VOICES_DIR = "/data"
voices = {}


def get_voice(name):
    if name not in voices:
        model_path = f"{VOICES_DIR}/{name}.onnx"
        voices[name] = PiperVoice.load(model_path)
    return voices[name]


@app.route("/api/tts", methods=["GET"])
def synthesize():
    text = request.args.get("text", "")
    voice_name = request.args.get("voice", "en_US-lessac-medium")

    if not text:
        return "Missing text parameter", 400

    voice = get_voice(voice_name)

    buf = io.BytesIO()
    with wave.open(buf, "wb") as wav:
        voice.synthesize_wav(text, wav)

    buf.seek(0)
    return Response(buf.read(), mimetype="audio/wav")


@app.route("/healthz")
def health():
    return "OK"


if __name__ == "__main__":
    get_voice("en_US-lessac-medium")
    app.run(host="0.0.0.0", port=5000)
