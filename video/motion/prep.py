"""Reads each still once for living.py: how near everything in it is
(pictures/depth/<still>.png, 16-bit, white is near) and where the faces are
(pictures/faces.json, MediaPipe's 478 points each).

  python video/motion/prep.py video/films/<film>/pictures <still.jpg> [<still.jpg> …]

It needs, in a virtual environment of its own (nothing here ships with
Taskiem):  pip install torch transformers mediapipe opencv-python-headless
and libegl1. The models are Depth Anything V2 Small (Apache 2.0, from
Hugging Face) and MediaPipe's face landmarker (Apache 2.0): give its
face_landmarker.task in FACE_MODEL.
"""
import json
import os
import sys
from pathlib import Path

import cv2
import mediapipe as mp
import numpy as np
import torch
from mediapipe.tasks.python import BaseOptions, vision
from transformers import AutoImageProcessor, AutoModelForDepthEstimation

NEAR = "depth-anything/Depth-Anything-V2-Small-hf"


def main():
    folder = Path(sys.argv[1])
    (folder / "depth").mkdir(exist_ok=True)
    book = folder / "faces.json"
    faces = json.loads(book.read_text()) if book.exists() else {}
    look = AutoImageProcessor.from_pretrained(NEAR)
    model = AutoModelForDepthEstimation.from_pretrained(NEAR).eval()
    options = vision.FaceLandmarkerOptions(base_options=BaseOptions(model_asset_path=os.environ["FACE_MODEL"]), num_faces=2, min_face_detection_confidence=0.3, min_face_presence_confidence=0.3)
    marker = vision.FaceLandmarker.create_from_options(options)

    def find(c):
        r = marker.detect(mp.Image(image_format=mp.ImageFormat.SRGB, data=np.ascontiguousarray(c)))
        return [np.array([[p.x * c.shape[1], p.y * c.shape[0]] for p in f]) for f in r.face_landmarks]

    for f in map(Path, sys.argv[2:]):
        im = cv2.cvtColor(cv2.imread(str(f)), cv2.COLOR_BGR2RGB)
        h, w = im.shape[:2]
        with torch.inference_mode():
            small = cv2.resize(im, (1280, 720), interpolation=cv2.INTER_AREA)
            d = model(**look(images=small, return_tensors="pt", size={"height": 518, "width": 924})).predicted_depth[0].numpy()
        d = (d - d.min()) / (d.max() - d.min())
        cv2.imwrite(str(folder / "depth" / f"{f.stem}.png"), (d * 65535).astype(np.uint16))
        got = find(im)
        if not got:  # small faces: look again in overlapping tiles
            for x in range(0, max(1, w - 1100), 360):
                got += [p + [x, 0] for p in find(im[0:1100, x:x + 1100])]
        kept = []
        for p in got:  # once each, and again up close
            c, s = p.mean(0), int(np.ptp(p[:, 1]))
            if any(np.hypot(*(c - np.mean(k, 0))) < 60 for k in kept):
                continue
            x, y = int(max(0, c[0] - 1.1 * s)), int(max(0, c[1] - 1.1 * s))
            near = find(im[y:y + int(2.2 * s), x:x + int(2.2 * s)])
            kept.append(((near[0] + [x, y]) if near else p).round(1).tolist())
        faces[f.stem] = kept
        print(f.stem, len(kept), "face(s): check that each is one, and drop any that is not from faces.json")
    book.write_text(json.dumps(faces, separators=(",", ":")))


main()
