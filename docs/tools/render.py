"""Render README.md from intro.md, lri.json and notes.json.

usage: render.py lri.json notes.json intro.md > README.md
"""
import json, sys

d = json.load(open(sys.argv[1]))
E, T = d['entries'], d['tags']
NOTES = json.load(open(sys.argv[2]))
INTRO = open(sys.argv[3]).read().rstrip()

GROUPS = [
    (0x6100, '0x5100', 'Messwerte'),
    (0x6102, '0x5102', 'Messwerte, erweitert'),
    (0x5200, '0x5200', 'Messwerte, zweite Abfrage (Alias zu 0x5100)'),
    (0x6380, '0x5380', 'DC-Messwerte je String'),
    (0x6180, '0x5180', 'Status'),
    (0x6182, '0x5182', 'Status, erweitert'),
    (0x6400, '0x5400', 'Zähler (64 bit)'),
    (0x6402, '0x5402', 'Zähler, erweitert'),
    (0x6800, '0x5800', 'Parameter'),
    (0x6802, '0x5802', 'Parameter, erweitert'),
]
KIND = {'u32': 'U32', 's32': 'S32', 'u64': 'U64', 'tags': 'Auswahl', 'string': 'Text'}
LVL = {'frei': 'frei', 'Benutzer': 'Ben.', 'Installateur': 'Inst.'}

def fmt(v, f):
    if v is None:
        return ''
    if f is None:
        return f'{v}'
    x = v * f
    return f'{x:g}'

def tag(t):
    return f'{t} {T[str(t)]}' if str(t) in T else str(t)

out = [INTRO]
known = {g for g, _, _ in GROUPS}
for g in sorted({e['group'] for e in E.values()} - known):
    GROUPS.append((g, f'0x{g - 0x1000:04X}' if g >= 0x6000 else f'0x{g:04X}', 'weitere Gruppe'))
for g, obj, title in GROUPS:
    rows = [e for e in E.values() if e['group'] == g]
    if not rows:
        continue
    out.append(f'\n## {g:04X}: {title}\n')
    out.append(f'Speedwire-Abfrage `{obj}`.\n')
    out.append('| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |')
    out.append('|---|---|---|---|---|---|---|---|---|---|---|---|')
    for e in sorted(rows, key=lambda e: e['code']):
        f = e.get('factor')
        fac = (f'{f:g}' + ('' if e.get('factor_src') == 'Gerät' else '' if e['src'] == ['extern'] else ' (Export)')) if f else (f"~{e['factor_hint']:g}" if e.get('factor_hint') else '')
        rng = ''
        rs = e.get('rng') or {}
        if rs:
            uniq = set(map(tuple, rs.values()))
            if len(uniq) == 1:
                lo, hi = uniq.pop()
                rng = f"{fmt(lo, f)} … {fmt(hi, f)}"
            else:
                rng = '; '.join(f"{k}: {fmt(v[0], f)} … {fmt(v[1], f)}" for k, v in sorted(rs.items()))
        if e['kind'] == 'tags' and e['tags']:
            rng = ', '.join(tag(t) for t in e['tags'])
        inst = max(e['inst'].values()) if e['inst'] else ''
        inst = inst if inst and inst > 1 else ''
        dev = [LVL.get(e['dev'].get(k), '–') for k in ('SHM', 'PV', 'SBS')]
        note = []
        if 'scan' not in e['src'] and 'export' in e['src']:
            note.append('nur im Export')
        if e['src'] == ['extern']:
            note.append('nicht an eigenen Geräten bestätigt')
        if f"{e['group']:04X}_{e['code']:04X}" in NOTES:
            note.insert(0, NOTES[f"{e['group']:04X}_{e['code']:04X}"])
        typ = KIND.get(e['kind'], f"0x{e['typ']:02X}" if e['typ'] is not None else '')
        out.append(f"| {e['code']:04X} | {e['name'] or ''} | {e.get('path') or ''} | {typ} | {e['unit'] or ''} | {fac} | {rng} | {inst} | "
                   f"{' | '.join(dev)} | {'; '.join(note)} |")

out.append('\n## Einheitencodes\n')
out.append('Wort 4 der Beschreibungsdatensätze (`x01`/`x03`-Abfragen), zugeordnet über die Einheit im Export. Die Weboberfläche rechnet manche Einheiten um (s in min, Ohm in kOhm/MOhm), deshalb stehen bei einem Code teils mehrere Einheiten. Basiseinheit ist vermutlich s bzw. Ohm.\n')
out.append('| Code | Einheit |')
out.append('|---|---|')
for k, v in sorted(d.get('units', {}).items(), key=lambda kv: int(kv[0])):
    out.append(f"| 0x{int(k):02X} | {', '.join(v)} |")
out.append('\n## Tag-Wörterbuch\n')
out.append('Texte aus der Weboberfläche (deutsch), abgeleitet aus Auswahlfeldern mit genau einem aktiven Tag.\n')
out.append('| Tag | Text |')
out.append('|---|---|')
for k, v in sorted(T.items(), key=lambda kv: int(kv[0])):
    out.append(f'| {k} | {v} |')
print('\n'.join(out))

