#!/usr/bin/env python3
"""Combine Mach-O slices into one universal binary (like `lipo -create`), no Xcode needed.
usage: fat_macho.py OUT IN_amd64 IN_arm64"""
import struct, sys

out_path, *ins = sys.argv[1:]
slices = [open(p, "rb").read() for p in ins]
aligns = [12 if struct.unpack("<i", d[4:8])[0] == 0x01000007 else 14 for d in slices]
hdr, body, off = [], [], 16384
for d, al in zip(slices, aligns):
    cpu, sub = struct.unpack("<ii", d[4:12])
    off = (off + (1 << al) - 1) // (1 << al) * (1 << al)
    hdr.append((cpu, sub, off, len(d), al)); body.append((off, d)); off += len(d)
out = bytearray(off)
out[0:8] = struct.pack(">II", 0xCAFEBABE, len(slices))
for i, h in enumerate(hdr):
    out[8 + 20 * i: 28 + 20 * i] = struct.pack(">iiIII", *h)
for o, d in body:
    out[o:o + len(d)] = d
open(out_path, "wb").write(out)
