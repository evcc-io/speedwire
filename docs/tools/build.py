"""Merge raw Speedwire scans and SMA web UI exports into lri.json.

usage: build.py lri.json [scan:DEV:LEVEL:FILE ...] [seen:DEV:LEVEL:FILE ...] [export:DEV:FILE ...]
"seen" takes the parsed (non-raw) scanner output and only records presence and type.
LEVEL is the login used for the scan: frei, Benutzer or Installateur.
An existing lri.json is extended, not replaced. Values are never stored.
"""
import os, re, sys, json
from collections import defaultdict

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from records import records
from exports import export

OUT = sys.argv[1]
SCANS, EXPORTS = [], []
for a in sys.argv[2:]:
    kind, rest = a.split(':', 1)
    if kind in ('scan', 'seen'):
        dev, lvl, path = rest.split(':', 2)
        SCANS.append((path, dev, lvl, kind))
    else:
        EXPORTS.append(rest.split(':', 1))

def group(obj):
    return obj + 0x1000 if 0x5000 <= obj < 0x6000 and obj != 0x5200 else obj

entries = {}  # (group, code) -> dict
tagtext = {}
if os.path.exists(OUT):
    old = json.load(open(OUT))
    for k, e in old['entries'].items():
        e['inst'] = defaultdict(int, e['inst'])
        e['tags'], e['src'] = set(e['tags']), set(e['src'])
        e['rng'] = {d: tuple(v) for d, v in (e.get('rng') or {}).items()}
        entries[(e['group'], e['code'])] = e
    tagtext = {int(k): v for k, v in old['tags'].items()}
def entry(g, code):
    return entries.setdefault((g, code), dict(group=g, code=code, dev={}, inst=defaultdict(int), typ=None, kind=None,
                                              name=None, unit=None, factor=None, min=None, max=None, tags=set(), src=set()))

raw = {}
def presence(path):
    for line in open(path):
        m = re.match(r'(\w{4}) code=(\w{4}) class=(\w\w) type=(\w\w) ', line)
        if m and m.group(1) in ('5100', '5180', '5400') and m.group(2) not in ('0000', 'ffff'):
            typ = int(m.group(4), 16)
            kind = 'tags' if typ & 0x08 else 'string' if typ & 0x10 else 'u64' if m.group(1) == '5400' else 's32' if typ & 0x40 else 'u32'
            yield dict(obj=int(m.group(1), 16), code=int(m.group(2), 16), cls=int(m.group(3), 16), typ=typ, kind=kind, tags=[], sel=[])

for path, dev, lvl0, mode in SCANS:
    seen = defaultdict(int)
    for r in (records(path) if mode == 'scan' else presence(path)):
        lvl = lvl0
        if r['kind'] == 'desc':
            e = entry(group(r['obj'] - 1), r['code'])
            e['src'].add('desc')
            e['desc'] = dict(tag=r['tag'], unitcode=r['unitcode'])
            if 1e-9 < abs(r['dfactor']) < 1e6:
                e['factor'] = round(r['dfactor'], 10)
                e['factor_src'] = 'Gerät'
            continue
        g = group(r['obj'])
        e = entry(g, r['code'])
        prev = e['dev'].get(dev)
        rank = {'frei': 0, 'Benutzer': 1, 'Installateur': 2}
        if prev is None or rank[lvl] < rank[prev]:
            e['dev'][dev] = lvl
        e['typ'] = r['typ'] if e['typ'] is None else e['typ']
        e['kind'] = r['kind']
        e['src'].add('scan')
        seen[(g, r['code'], dev)] += 1
        if 'min' in r:
            e.setdefault('rng', {})[dev] = (r['min'], r['max'])
        if r['kind'] == 'tags':
            e['tags'].update(r['tags'])
        raw.setdefault((dev, g, r['code']), r)
    for (g, code, dev), n in seen.items():
        entries[(g, code)]['inst'][dev] = max(entries[(g, code)]['inst'][dev], n)

# names, units, factors and tag texts from web UI exports
def num(s):
    m = re.match(r'^(-?\d{1,3}(?:\.\d{3})*(?:,\d+)?)(?:\s+(\S.*))?$', s)
    if not m:
        return None, None, None
    t = m.group(1)
    dec = len(t.split(',')[1]) if ',' in t else 0
    return float(t.replace('.', '').replace(',', '.')), m.group(2) or '', dec

for dev, path in EXPORTS:
    for x in export(path):
        e = entry(x['group'], x['code'])
        e['src'].add('export')
        if e['name'] is None:
            e['name'] = x['name']
        if x.get('path') and not e.get('path'):
            e['path'] = x['path']
        if e['typ'] is None:
            e['typ'] = x['typ']
        if x['idx']:
            e['inst']['Export'] = max(e['inst']['Export'], ord(x['idx'][0]) - 64)
        r = raw.get((dev, x['group'], x['code']))
        if r and r['kind'] == 'tags' and len(r['sel']) == 1 and x['disp'] and not x['disp'].startswith('---') and x['idx'] in (None, 'A'):
            tagtext.setdefault(r['sel'][0], x['disp'])
        v, unit, dec = num(x['disp'])
        if v is None or (r and r['kind'] in ('tags', 'string')):
            continue
        if unit and e['unit'] is None:
            e['unit'] = unit
        if r and r.get('val') not in (None, 0) and e['factor'] is None and r['kind'] != 'u64':
            ratio = v / r['val']
            for f in (1, 0.1, 0.01, 0.001, 0.0001, 1/60, 1/3600, 1/86400):
                if abs(ratio - f) <= abs(f) * 0.02:
                    e['factor'] = f
                    break
        if e['factor'] is None and dec:
            e['factor_hint'] = 10 ** -dec

# names by LRI from other groups (0x5200 / 0x5380 are aliases)
byname = {}
for (g, c), e in entries.items():
    if e['name']:
        byname.setdefault(c, e['name'])
for (g, c), e in entries.items():
    if not e['name'] and c in byname:
        e['name'] = byname[c]

# unit codes: descriptor code -> unit text from exports
units = {}
for e in entries.values():
    if e.get('desc') and e.get('unit'):
        units.setdefault(e['desc']['unitcode'], set()).add(e['unit'])

json.dump(dict(entries={f'{g:04X}_{c:04X}': {**e, 'dev': e['dev'], 'inst': dict(e['inst']), 'tags': sorted(e['tags']),
                                             'src': sorted(e['src'])}
                        for (g, c), e in entries.items()},
               tags={str(k): v for k, v in sorted(tagtext.items())},
               units={str(k): sorted(v) for k, v in sorted(units.items())}),
          open(OUT, 'w'), indent=1, ensure_ascii=False, default=str)
print(len(entries), 'entries', len(tagtext), 'tags')
