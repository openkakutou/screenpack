# Module: default-assets
**Role:** Python script that draws the default screenpack's original images and sprite sheets and synthesizes its sounds as WAV (then encoded to OGG with ffmpeg).
**Files:** `tools/default-assets/generate.py`
**Exports:** script `python3 tools/default-assets/generate.py [wav-dir]` — images and sheet descriptions into `default/images/`; sounds only when `wav-dir` is given
**Depends on:** none (writes into `default/`, which `modules/default.md` embeds)
