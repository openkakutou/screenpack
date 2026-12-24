"""Generate the default screenpack's sound sources.

Run from the repository root:  python3 tools/default-assets/generate.py <folder for the WAV files>
The sounds are written as WAV to that folder, then encoded to OGG Vorbis with
ffmpeg (see tools/default-assets/README.md). Everything this script makes is
original and released under the repository's MIT license. The images are made
by look.sh and stripes.sh.
"""
import math
import os
import struct
import sys
import wave

RATE = 44100


def tone(path, notes, volume=0.4):
    """notes: (frequency Hz, duration s) pairs, a short decaying square-ish blip each."""
    samples = []
    for freq, dur in notes:
        n = int(RATE * dur)
        for i in range(n):
            t = i / RATE
            env = math.exp(-6 * t / dur)
            v = math.sin(2 * math.pi * freq * t) + 0.3 * math.sin(2 * math.pi * 2 * freq * t)
            samples.append(volume * env * v / 1.3)
    write_wav(path, samples)


def music(path):
    """An 8-second loop: a slow pad over four chords."""
    chords = [(220.0, 261.63, 329.63), (174.61, 220.0, 261.63), (196.0, 246.94, 293.66), (164.81, 207.65, 246.94)]
    samples = []
    for chord in chords:
        n = RATE * 2
        for i in range(n):
            t = i / RATE
            env = min(1, t / 0.4) * min(1, (2 - t) / 0.4)
            v = sum(math.sin(2 * math.pi * f * t) + 0.2 * math.sin(2 * math.pi * f * 2.01 * t) for f in chord)
            samples.append(0.12 * env * v)
    write_wav(path, samples)


def write_wav(path, samples):
    with wave.open(path, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(RATE)
        w.writeframes(b"".join(struct.pack("<h", int(max(-1, min(1, s)) * 32767)) for s in samples))


def main():
    out = sys.argv[1]
    os.makedirs(out, exist_ok=True)
    tone(os.path.join(out, "move.wav"), [(880, 0.06)])
    tone(os.path.join(out, "confirm.wav"), [(660, 0.07), (990, 0.12)])
    tone(os.path.join(out, "cancel.wav"), [(660, 0.07), (440, 0.12)])
    tone(os.path.join(out, "error.wav"), [(180, 0.18)], volume=0.5)
    tone(os.path.join(out, "tick.wav"), [(1320, 0.05)], volume=0.3)
    tone(os.path.join(out, "gameover.wav"), [(392, 0.25), (330, 0.25), (262, 0.6)])
    music(os.path.join(out, "theme.wav"))


main()
