"""Build-time script to export FastPitch + HiFi-GAN models to ONNX format.

Run during Docker build to cache ONNX models in the image layer.
Falls back gracefully if export is not possible.
"""

import os
import sys
import logging

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("export-onnx")

MODELS_DIR = os.getenv("MODELS_DIR", "/models")


def export_language(lang: str, lang_dir: str):
    try:
        import torch
        from TTS.utils.synthesizer import Synthesizer

        model_path = os.path.join(lang_dir, "fastpitch", "best_model.pth")
        config_path = os.path.join(lang_dir, "fastpitch", "config.json")
        vocoder_path = os.path.join(lang_dir, "hifigan", "best_model.pth")
        vocoder_config = os.path.join(lang_dir, "hifigan", "config.json")

        if not os.path.exists(model_path):
            model_path = os.path.join(lang_dir, "best_model.pth")
            config_path = os.path.join(lang_dir, "config.json")

        if not os.path.exists(model_path):
            logger.warning(f"No model found for {lang} at {lang_dir}")
            return False

        synth = Synthesizer(
            tts_checkpoint=model_path,
            tts_config_path=config_path,
            vocoder_checkpoint=vocoder_path,
            vocoder_config=vocoder_config,
            use_cuda=False,
        )

        fastpitch_onnx = os.path.join(lang_dir, "fastpitch.onnx")
        hifigan_onnx = os.path.join(lang_dir, "hifigan.onnx")

        tts_model = synth.tts_model
        tts_model.eval()

        dummy_tokens = torch.randint(0, 100, (1, 50))
        dummy_lengths = torch.tensor([50])

        try:
            torch.onnx.export(
                tts_model,
                (dummy_tokens, dummy_lengths),
                fastpitch_onnx,
                input_names=["tokens", "lengths"],
                output_names=["mel"],
                dynamic_axes={
                    "tokens": {0: "batch", 1: "seq"},
                    "lengths": {0: "batch"},
                    "mel": {0: "batch", 1: "mel_channels", 2: "time"},
                },
                opset_version=17,
            )
            logger.info(f"FastPitch ONNX export for {lang}: {fastpitch_onnx}")
        except Exception as e:
            logger.warning(f"FastPitch ONNX export failed for {lang}: {e}")
            return False

        vocoder_model = synth.vocoder_model
        if vocoder_model is not None:
            vocoder_model.eval()
            dummy_mel = torch.randn(1, 80, 100)
            try:
                torch.onnx.export(
                    vocoder_model,
                    dummy_mel,
                    hifigan_onnx,
                    input_names=["mel"],
                    output_names=["audio"],
                    dynamic_axes={
                        "mel": {0: "batch", 2: "time"},
                        "audio": {0: "batch", 1: "time"},
                    },
                    opset_version=17,
                )
                logger.info(f"HiFi-GAN ONNX export for {lang}: {hifigan_onnx}")
            except Exception as e:
                logger.warning(f"HiFi-GAN ONNX export failed for {lang}: {e}")
                if os.path.exists(fastpitch_onnx):
                    os.remove(fastpitch_onnx)
                return False

        return True

    except Exception as e:
        logger.warning(f"ONNX export failed for {lang}: {e}")
        return False


def main():
    if not os.path.exists(MODELS_DIR):
        logger.info(f"Models directory {MODELS_DIR} not found, skipping export")
        return

    languages = os.getenv("LANGUAGES", "hi").split(",")
    exported = 0

    for lang in languages:
        lang = lang.strip()
        lang_dir = os.path.join(MODELS_DIR, lang)
        if os.path.exists(lang_dir):
            if export_language(lang, lang_dir):
                exported += 1

    logger.info(f"ONNX export complete: {exported}/{len(languages)} languages")


if __name__ == "__main__":
    main()
    sys.exit(0)
