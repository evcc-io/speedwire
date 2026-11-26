import re, struct

def records(path):
    """yield dicts for every record in a raw scan file"""
    for line in open(path):
        m = re.match(r'(\w{4}) \S+ (?:pc=\d+ )?params=\[(\w+) (\w+)\] raw\((\d+)\)=(.*)', line.strip())
        if not m:
            continue
        obj, a, b, n, hx = m.groups()
        raw = bytes.fromhex(hx.replace(' ', ''))
        cnt = int(b, 16) - int(a, 16) + 1
        if cnt <= 0 or len(raw) % cnt:
            continue
        rl = len(raw) // cnt
        for i in range(cnt):
            r = raw[i*rl:(i+1)*rl]
            cls, code, typ = r[0], struct.unpack('<H', r[1:3])[0], r[3]
            if code in (0x0000, 0xFFFF):
                continue
            p = r[8:]
            d = dict(obj=int(obj, 16), code=code, cls=cls, typ=typ, len=rl)
            if rl == 36 and d['obj'] & 1:
                w = struct.unpack('<7I', p[:28])
                f = struct.unpack('<f', p[20:24])[0]
                d.update(kind='desc', tag=w[0] & 0xffffff, unitcode=w[4] & 0xffffff, dfactor=f)
                yield d
                continue
            if typ & 0x10 and not typ & 0x08:
                d['kind'] = 'string'
            elif rl == 16:
                d['kind'] = 'u64'
                v = struct.unpack('<Q', p[:8])[0]
                d['val'] = None if v in (0xffffffffffffffff, 0x8000000000000000) else v
            elif typ & 0x08:
                d['kind'] = 'tags'
                tags, sel = [], []
                for j in range(0, len(p) - 3, 4):
                    v = struct.unpack('<I', p[j:j+4])[0]
                    if v == 0xfffffe:
                        break
                    if v & 0xffffff == 0xfffffd:
                        continue
                    tags.append(v & 0xffffff)
                    if v >> 24 == 1:
                        sel.append(v & 0xffffff)
                d['tags'], d['sel'] = tags, sel
            else:
                signed = bool(typ & 0x40)
                f = '<i' if signed else '<I'
                w = [struct.unpack(f, p[j:j+4])[0] for j in range(0, len(p) - 3, 4)]
                nan = -0x80000000 if signed else 0xffffffff
                d['kind'] = 's32' if signed else 'u32'
                if rl == 40:
                    d['min'], d['max'], d['val'] = w[0], w[2], w[4]
                    d['param'] = True
                else:
                    d['val'] = w[0]
                if d.get('val') in (nan, 0xfffffffe if not signed else None):
                    d['val'] = None
            yield d
