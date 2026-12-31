"""Runs before the model script: an empty scene, and the helpers at hand."""
import os
import sys

sys.path.insert(0, os.environ["SVGM_LIB"])
sys.dont_write_bytecode = True
import svgm_model  # noqa: E402

svgm_model.clear()
