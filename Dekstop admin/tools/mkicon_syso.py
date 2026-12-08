"""Buat file rsrc_windows_amd64.syso (resource ikon) dari file .ico tanpa tool tambahan.
Pemakaian: python3 mkicon_syso.py app.ico rsrc_windows_amd64.syso
"""
import struct, sys

ico = open(sys.argv[1], "rb").read()
_, _, count = struct.unpack_from("<HHH", ico, 0)
images, group = [], b""
for i in range(count):
    w, h, cc, res, planes, bpp, size, off = struct.unpack_from("<BBBBHHII", ico, 6 + 16 * i)
    images.append(ico[off:off + size])
    group += struct.pack("<BBBBHHIH", w, h, cc, res, planes, bpp, size, i + 1)
group = struct.pack("<HHH", 0, 1, count) + group

LANG = 0x0409
# (type, [(id, data)])
tree = [(3, [(i + 1, d) for i, d in enumerate(images)]), (14, [(1, group)])]

def dir_size(n):
    return 16 + 8 * n

# layout: root dir, type dirs, name dirs (lang dirs), data entries, data
off = dir_size(len(tree))
type_off = []
for t, items in tree:
    type_off.append(off); off += dir_size(len(items))
lang_off = []
for t, items in tree:
    lang_off.append([]);
    for _ in items:
        lang_off[-1].append(off); off += dir_size(1)
entry_off = []
for t, items in tree:
    entry_off.append([])
    for _ in items:
        entry_off[-1].append(off); off += 16
data_off = []
for t, items in tree:
    data_off.append([])
    for _, d in items:
        off = (off + 7) & ~7
        data_off[-1].append(off); off += len(d)
total = (off + 7) & ~7

buf = bytearray(total)
relocs = []
def put_dir(at, entries):
    struct.pack_into("<IIHHHH", buf, at, 0, 0, 0, 0, 0, len(entries))
    for k, (ident, target, is_dir) in enumerate(entries):
        struct.pack_into("<II", buf, at + 16 + 8 * k, ident, target | (0x80000000 if is_dir else 0))

put_dir(0, [(t, type_off[i], True) for i, (t, _) in enumerate(tree)])
for i, (t, items) in enumerate(tree):
    put_dir(type_off[i], [(ident, lang_off[i][j], True) for j, (ident, _) in enumerate(items)])
    for j, (ident, d) in enumerate(items):
        put_dir(lang_off[i][j], [(LANG, entry_off[i][j], False)])
        struct.pack_into("<IIII", buf, entry_off[i][j], data_off[i][j], len(d), 0, 0)
        relocs.append(entry_off[i][j])
        buf[data_off[i][j]:data_off[i][j] + len(d)] = d

raw_ptr = 20 + 40
reloc_ptr = raw_ptr + total
sym_ptr = reloc_ptr + 10 * len(relocs)
out = struct.pack("<HHIIIHH", 0x8664, 1, 0, sym_ptr, 1, 0, 0)
out += struct.pack("<8sIIIIIIHHI", b".rsrc", 0, 0, total, raw_ptr, reloc_ptr, 0, len(relocs), 0, 0x40000040)
out += bytes(buf)
for r in relocs:
    out += struct.pack("<IIH", r, 0, 3)  # IMAGE_REL_AMD64_ADDR32NB
out += struct.pack("<8sIhHBB", b".rsrc", 0, 1, 0, 3, 0)
out += struct.pack("<I", 4)
open(sys.argv[2], "wb").write(out)
print("ok", count, "icons,", len(out), "bytes")
