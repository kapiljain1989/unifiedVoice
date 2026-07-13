"""Build-time script to export Indic Conformer model to ONNX format.

Run during Docker build to cache the ONNX model in the image layer.
Falls back gracefully if export is not possible (complex custom model ops).
"""

import os
import sys
import logging

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("export-onnx")

OUTPUT_PATH = os.getenv("ONNX_MODEL_PATH", "/models/indic_conformer.onnx")


def export():
    os.makedirs(os.path.dirname(OUTPUT_PATH), exist_ok=True)

    try:
        import torch
        from transformers import AutoModel

        logger.info("Loading PyTorch model...")
        model = AutoModel.from_pretrained(
            "ai4bharat/indic-conformer-600m-multilingual",
            trust_remote_code=True,
        )
        model.eval()

        # The indic-conformer model uses NeMo's hybrid RNNT/CTC architecture.
        # Full ONNX export of the complete model may not be straightforward due
        # to custom ops. Try using optimum or manual encoder export.
        try:
            from optimum.exporters.onnx import main_export
            logger.info("Attempting export via optimum...")
            main_export(
                "ai4bharat/indic-conformer-600m-multilingual",
                output=os.path.dirname(OUTPUT_PATH),
                trust_remote_code=True,
            )
            logger.info(f"ONNX export successful: {OUTPUT_PATH}")
            return True
        except Exception as e:
            logger.warning(f"Optimum export failed: {e}")

        # Manual encoder-only export as fallback
        logger.info("Attempting manual encoder ONNX export...")
        if hasattr(model, "encoder"):
            dummy_input = torch.randn(1, 16000 * 5)  # 5 seconds of audio
            dummy_length = torch.tensor([16000 * 5])

            torch.onnx.export(
                model.encoder,
                (dummy_input, dummy_length),
                OUTPUT_PATH,
                input_names=["audio", "length"],
                output_names=["encoded", "encoded_length"],
                dynamic_axes={
                    "audio": {0: "batch", 1: "time"},
                    "length": {0: "batch"},
                    "encoded": {0: "batch", 1: "time"},
                    "encoded_length": {0: "batch"},
                },
                opset_version=17,
            )
            logger.info(f"Encoder ONNX export successful: {OUTPUT_PATH}")
            return True

        logger.warning("Model does not have a standard encoder attribute")
        return False

    except Exception as e:
        logger.warning(f"ONNX export failed (will use PyTorch at runtime): {e}")
        return False


if __name__ == "__main__":
    success = export()
    if not success:
        logger.info("ONNX export skipped — PyTorch will be used at runtime")
    sys.exit(0)  # Never fail the build
