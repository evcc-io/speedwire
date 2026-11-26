import re, html


def _text(s):
    return html.unescape(re.sub(r'<[^>]+>', '', s)).strip()


def export(path):
    """yield one dict per row of an SMA web UI export; grouped exports also give the menu path"""
    s = open(path, encoding='utf-8', errors='replace').read()
    heads = []
    for m in re.finditer(r'<h([1-6])[^>]*>(.*?)</h\1>|<tr>(.*?)</tr>', s, re.S):
        if m.group(1):
            level = int(m.group(1))
            heads = heads[:level - 1] + [_text(m.group(2))]
            continue
        tds = [_text(t) for t in re.findall(r'<td[^>]*>(.*?)</td>', m.group(3), re.S)]
        if len(tds) < 3 or '_' not in tds[2]:
            continue
        label, disp, cid = tds[0], tds[1], tds[2]
        g, rest = cid.split('_')
        n = re.match(r'(.*?)\s*(\[(\w+)\])?$', label)
        yield dict(group=int(g, 16), typ=int(rest[0:2], 16), code=int(rest[2:6], 16), idx=n.group(3),
                   name=n.group(1).strip(), disp=disp, path=' › '.join(h for h in heads if h))
