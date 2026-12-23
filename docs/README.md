# Speedwire-Datenpunkte (LRI)

Zuordnung der über Speedwire (SMA Net2, UDP 9522) lesbaren Datenpunkte zu Namen, Typ, Einheit und erforderlicher Anmeldung. Die Tabelle wächst mit jedem Scan und jeder Bestätigung. Unsicheres ist als solches markiert.

Diese Datei wird erzeugt, Änderungen gehören in `intro.md`, `notes.json` oder `lri.json` (siehe [Pflege](#pflege)).

## Quellen

| Kürzel | Gerät | SUSy-ID | Quelle |
|---|---|---|---|
| SHM | Sunny Home Manager 2.0 | 372 | Scan der Abfragen `0x5100`, `0x5180`, `0x5200`, `0x5400`, `0x5800` |
| PV | Sunny Tripower 5.0 (2 Strings) | 378 | Scan aller zehn Abfragen, Export aller Momentanwerte und Parameter aus der Weboberfläche |
| SBS | Sunny Boy Storage 3.7-10 | 361 | Scan aller zehn Abfragen, Export aller Momentanwerte und Parameter aus der Weboberfläche |

Namen, Einheiten und Faktoren stammen aus den Exporten von SBS und PV. SMA verwendet die LRI geräteübergreifend, deshalb gelten die Namen auch für SHM und PV.

## Abfrage

Eine Abfrage enthält das Abfrageobjekt (zum Beispiel `0x5100`) und einen LRI-Bereich `Start`/`Ende` mit je 4 Byte: `0x00` + LRI (2 Byte) + Klasse (1 Byte). `0x00263F00`–`0x00263FFF` liefert also LRI `0x263F` in allen Klassen.

Die Weboberfläche zeigt dieselben Datenpunkte als Kanal-ID `GGGG_TTLLLLKK`: Gruppe, Typ-Byte, LRI und Klasse bzw. Index. Gruppe und Abfrageobjekt unterscheiden sich um `0x1000`:

| Gruppe (Export) | Abfrage | Inhalt |
|---|---|---|
| 6100 | 0x5100 | Messwerte |
| 6102 | 0x5102 | Messwerte, erweitert |
| 6180 | 0x5180 | Status |
| 6182 | 0x5182 | Status, erweitert |
| 6400 | 0x5400 | Zähler |
| 6402 | 0x5402 | Zähler, erweitert |
| 6800 | 0x5800 | Parameter |
| 6802 | 0x5802 | Parameter, erweitert |
| – | 0x5200 | liefert dieselben LRI wie 0x5100 (bei Batteriewerten Min/Max statt Momentanwert) |
| 6380 | 0x5380 | DC-Werte je String |

Statuscodes der Antwort: `0x00` Werte folgen, `0x14` Abfrageobjekt unbekannt, `0x15` keine Werte im Bereich, `0x17` nicht angemeldet.

Große Antworten verteilt das Gerät auf mehrere Pakete, Obergrenze etwa 980 Byte. Der Paketzähler im Kopf jedes Pakets zählt die noch folgenden Pakete herunter bis 0, die Paketkennung bleibt gleich. Die Parameter jedes Pakets nennen den ersten und letzten Datensatz-Index, die Indizes schließen über die Pakete lückenlos an. Instanzen einer LRI sind fortlaufende Datensätze derselben Klasse, eine Abfrage einzelner Klassen teilt sie nicht auf.

## Abfragegruppen

Die Geräte beantworten auch ohne Anmeldung jede Abfragekennung: `0x14` heißt unbekannt, `0x17` bekannt, aber Anmeldung nötig, `0x15` bekannt und ohne Anmeldung zulässig. Eine Suche über alle Kennungen `0x0000`–`0xFFFF` (Scanner-Option `-probe`) ergab bei PV und SBS dieselben Kennungen, die SBS hat zusätzlich `7090`, `71E0`, `72A0`, `72B0` und `7FC3`.

- Jede Gruppe ist unter der Abfrage- und der Export-Kennung erreichbar (`5100` und `6100`).
- Bereich `0x5xxx`: `5100`, `5101`, `5102`, `5103`, `5104`, `5105`, `5106`, `5107`, `5180`, `5181`, `5182`, `5183`, `5186`, `5187`, `5200`, `5201`, `5202`, `5203`, `5300`, `5301`, `5304`, `5305`, `5310`, `5311`, `5322`, `5323`, `5326`, `5327`, `5380`, `5381`, `5386`, `5387`, `5400`, `5401`, `5402`, `5403`, `5404`, `5405`, `5406`, `5407`, `5800`, `5801`, `5802`, `5803`, `5804`, `5805`, `5806`, `5807`, `580E`, `580F`, `5A02`, `5B04`, `5C00`, `5C02`, `5C04`, `5C06`, `5D00`, `5E00`
- Ohne Anmeldung lesbar sind `580E` und `580F`. `580E` liefert eine kleine Auswahl von Typenschild-Parametern (`821E`, `821F`, `8220`, `841E`, `841F`, `8E7B`, `A21E`) im 40-Byte-Format. `580F` liefert zu denselben LRI 36-Byte-Datensätze mit Beschreibung: Text-Tag, Datenformat und einen Faktor als IEEE-754-Float (`0x3F800000` = 1,0). Dasselbe gilt für `5101`, `5181`, `5201`, `5301`, `5381`, `5401` und `5801`: Sie liefern Beschreibungen zur Gruppe darunter (mit Benutzer-Anmeldung, je 36 Byte):

| Wort | Inhalt |
|---|---|
| 0 | `0x01` + Text-Tag des Namens |
| 1–3 | unbekannt (`0x0F`/`0x09`/`0x03`, `0xC1`, Flags) |
| 4 | Einheitencode, oberstes Byte gelegentlich `0x01` (siehe [Einheitencodes](#einheitencodes)) |
| 5 | Faktor als IEEE-754-Float, `2^32` = kein Faktor |
| 6 | 0 |

Die Spalte Faktor nutzt diese Gerätewerte, wo vorhanden. Beschreibungen zu den erweiterten Gruppen (`x02`) liefern vermutlich `5103`, `5183`, `5403` und `5803`. Mit Benutzer-Anmeldung antworten sie mit `0x17`, genau wie die `x02`-Gruppen selbst. Mit Installateur-Anmeldung liefern sie Beschreibungen im selben Format (Stichprobe: `8970`, `9241`, `95AC`, `4935`, `4966`). Beschreibungen der erweiterten Gruppen brauchen also die Installateur-Anmeldung. Für die Beschreibungen der Basisgruppen (`x01`) ist nicht sicher belegt, ob die Benutzer-Anmeldung reicht. `5300` beschreibt dieselben DC-LRI wie `5380`. `5322` lieferte trotz der Gruppe `6322` im STP-Export mit Benutzer-Anmeldung keine Daten.
- Weitere Befehlsfamilien: `1100`, `1102`, `2011`, `2013`, `2015`, `2017`, `2021`, `2023`, `2031`, `2035`, `2041`, `2043`, `2045`, `2047`, `2103`, `2104`, `2105`, `2106`, `210A`, `210B`, `2110`, `2111`, `2112`, `2113`, `2114`, `2115`, `2116`, `2120`, `2130`, `2181`, `2183`, `2187`, `2311`, `2901`, `2902`, `2903`, `2904`, `7000`, `7010`, `7012`, `7014`, `7016`, `7020`, `7030`, `7040`, `7050`, `7060`, `70A0`, `70B0`, `70C0`, `70E0`, `7190`, `7280`, `7290`, `7FC2`, `7FD2`, `7FD3`, `7FE2`, `7FE3`, `7FF2`, `7FF3`, `F000`, `F020`, `FFF4`, `FFF5`, `FFF6`, `FFF7`, `FFF8`, `FFF9`, `FFFA`, `FFFB`, `FFFC`, `FFFD`, `FFFE`. `70xx` passt zu Archiv- und Ereignisdaten, `FFFD` ist die Anmeldung. Ihre Bedeutung ist sonst ungeprüft.

Mit Anmeldung werden nur Kennungen gescannt, deren Lesefunktion belegt ist. Bei unbekannten Kennungen könnte es sich um Schreibbefehle handeln, die den Abfragebereich als Daten auffassen.

## Datensatzformat

Jeder Datensatz beginnt mit 8 Byte: Klasse (1), LRI (2, little endian), Typ (1), Zeitstempel (4). Der Rest hängt vom Abfrageobjekt und vom Typ ab:

| Länge | Vorkommen | Inhalt nach dem Kopf |
|---|---|---|
| 28 | Messwerte (`0x51xx`, `0x52xx`, `0x53xx`) | 5 × 4 Byte: Wert, Wert, Wert, Wert, Kennung. Bei `0x5200` stehen dort Minimum, Maximum, Wert |
| 16 | Zähler (`0x54xx`) | 8 Byte Zählerstand |
| 40 | Auswahl, Text, Parameter (`0x58xx`) | 32 Byte |

Bei Parametern (40 Byte, Typ U32/S32) enthalten die 32 Byte `Min, Min, Max, Max, Wert, Wert, 0, 0`. Bei Auswahlfeldern (Typ-Bit `0x08`) folgen bis zu 8 Tags mit je 4 Byte: untere 24 Bit Tag-Nummer, oberstes Byte `0x01` markiert die aktive Auswahl, `0xFFFFFE` beendet die Liste, `0xFFFFFD` ist ein Platzhalter. Textfelder (Typ-Bit `0x10`) enthalten 32 Byte ASCII.

Typ-Byte: `0x00` U32, `0x40` S32, `0x08` Auswahl, `0x10` Text. Das Bit `0x80` tritt beim SHM auf (`0x80`, `0xC0`), seine Bedeutung ist offen.

Ungültige Werte: `0x80000000` (S32), `0xFFFFFFFF` und `0xFFFFFFFE` (U32), `0x8000000000000000` und `0xFFFFFFFFFFFFFFFF` (Zähler).

## Spalten

- **LRI**: Datenpunkt ohne Klasse.
- **Menü**: Pfad in der Weboberfläche, aus dem gruppierten Export.
- **Typ**: U32, S32, U64 (Zähler), Auswahl, Text.
- **Faktor**: Rohwert × Faktor = Anzeigewert. Quelle ist die Beschreibung vom Gerät, sonst Rohwert und Export (`(Export)`). `~` heißt, der Faktor ist nur aus den Nachkommastellen geschätzt.
- **Bereich**: Minimum und Maximum bei Parametern (bereits mit Faktor), bei Auswahlfeldern die möglichen Tags. Weichen die Geräte ab, steht der Bereich je Gerät da.
- **Anz.**: Anzahl der Instanzen (Klassen bzw. Indizes `[A]`, `[B]`, …), wenn mehr als eine.
- **SHM / PV / SBS**: niedrigste Anmeldung, mit der der Datenpunkt gelesen wurde. `frei` ohne Anmeldung, `Ben.` Benutzer, `Inst.` Installateur, `–` vom Gerät nicht geliefert.

`PvGen.PvW` (`46C2`) und `PvGen.PvWh` (`46C3`) liefern PV-Leistung und PV-Ertrag des Wechselrichters.

Bei PV und SBS sind die Basisgruppen (`0x5100`, `0x5180`, `0x5200`, `0x5380`, `0x5400`, `0x5800`) mit Benutzer-Anmeldung lesbar. Die erweiterten Gruppen `0x5102`, `0x5182`, `0x5402` und `0x5802` antworten mit Benutzer-Anmeldung mit `0x17` und brauchen den Installateur-Zugang. Datenpunkte, die nur in Scans mit Installateur-Anmeldung auftauchten, stehen als `Inst.`, auch wenn sie in einer Basisgruppe liegen. Für sie ist die Benutzer-Stufe nicht nachgewiesen. Welche Stufe zum Schreiben nötig ist, ist ungeprüft.

## Anmeldung am Home Manager

Ein erster Scan des SHM lieferte Werte ohne Anmeldung. Spätere Abfragen beantwortete er durchgehend mit `0x17` (nicht angemeldet). Auf den Anmeldebefehl antwortet er nicht, weder mit `0000` noch mit dem Gerätepasswort. Vermutlich galt beim ersten Scan eine Sitzung eines anderen Programms von derselben IP. Die Spalte SHM zeigt deshalb `frei`, ist aber nicht reproduzierbar.

## Abregelung und Batteriesteuerung

**Abregelung** (Gruppe 6800, Benutzer): `Inverter.WLim` (`832A`) als feste Grenze, `PCC.WMaxMod`/`PCC.WMax`/`PCC.WMaxNom` (`92D6`–`92D8`) als Einspeisebegrenzung am Netzanschlusspunkt. `PCC.WMaxAsym` (`9234`) ist die Schieflastbegrenzung, keine Abregelung.

**Batteriesteuerung** (SBS, Gruppe 6802, lesbar nur als Installateur): Mit `Inverter.WModCfg.WMod` (`9241`) = „Externe Wirkleistungsvorgabe“ folgt die SBS einem Energiemanager. Dieser gibt laufend eine Ober- und eine Untergrenze der Wirkleistung vor (positiv Entladen, negativ Laden). Bleibt die Vorgabe aus, gelten nach `TmsOut` die Rückfallwerte `FlbWMax`/`FlbWMin` (`92E5`–`92E7`, `95AA`–`95B0`, zwei Kanäle). `BatUsDm.WCtlComCfg.BatChaSttMin/Max` (`8956`/`8957`) begrenzen dabei den SoC. Welche Kanäle der SHM für die Grenzen beschreibt, ist unbekannt: Sie sind flüchtig, stehen in keinem Export und wurden noch nicht mitgeschnitten. `Operation.WMaxLimSrc`/`WMinLimSrc` (Gruppe 6182, `523C`/`523D`) zeigen die Quelle der aktiven Grenze.

## Gerätesuche

Wechselrichter beantworten die Discovery-Anfrage nicht jedes Mal. Bei mehreren Suchen kurz nacheinander blieben Antworten aus, eine Abfrage direkt an die IP funktioniert immer. Der SHM beantwortet eine Abfrage an seine IP nicht, er ist nur an seinen Telegrammen zu erkennen. Er sendet außerdem selbst Abfragen als Multicast (alle 5 s Gruppe `6100`: `295A`, `263F`, `4969`–`496A`), diese haben den Lesebefehl `0x00` statt der Antwort `0x01`.

## Offene Punkte

- Schreibbefehl für Parameter: `Client.Write` nutzt Befehl `0x0A` mit dem Datensatz aus Kopf und Wert, abgeleitet vom Setzen der Uhrzeit. Am Gerät noch nicht bestätigt, ebenso die nötige Anmeldung.
- Flüchtige Steuerkanäle des SHM zur SBS: Mitschnitt des Verkehrs zwischen SHM und SBS fehlt.
- Tabellen `9522`/`9523` und `954C`/`954D` (Gruppe 6800): Bedeutung unbekannt.
- Lücken PV/SBS: Der vollständige Scan aller Gruppen lief ohne Timeouts. Antworten über etwa 960 Byte kommen in mehreren Paketen, der Scanner liest nur das erste und teilt große Bereiche deshalb bis auf einzelne LRI. LRI mit vielen Instanzen (PV: `6524`–`652C`, `8525`–`8536`, 16 Fälle) schickt das Gerät in mehreren Paketen. Der Scanner liest alle Folgepakete, der Nachscan dieser 16 LRI ist vollständig.
- Gruppe `6322` (Abfrage vermutlich `0x5322`, `851E`, `851F`, `854D`) steht nur im Export und wurde nicht gescannt.
- Lücken SHM: 77 Bereiche zu je 64 LRI liefen in Timeouts, ein neuer Scan scheitert an der Anmeldung.
- Ein viertes Gerät im Netz antwortet nicht auf Speedwire.

## Pflege

Werkzeuge in `tools/`, alle in Python 3 ohne Abhängigkeiten. Scans mit dem Kommandozeilenwerkzeug der Bibliothek:

```bash
go run ./cmd/speedwire scan -host <IP> -obj 5100,5180,5200,5380,5400,5800 -from 0000 -to ffff -step 64 > scan.txt
```

`SPEEDWIRE_PASSWORD` setzt das Passwort, ohne Passwort wird ohne Anmeldung gelesen. `-installer` meldet als Installateur an. `speedwire probe -range 5000-5fff` sucht gültige Abfragekennungen und funktioniert ohne Anmeldung. Danach einarbeiten, neu erzeugen und den Katalog aktualisieren:

```bash
cd docs
python3 -I tools/build.py lri.json scan:SBS:Benutzer:scan.txt export:SBS:export.html
python3 -I tools/render.py lri.json notes.json intro.md > README.md
go generate ../catalog
```

`build.py` erweitert eine vorhandene `lri.json` und speichert keine Messwerte, Texte oder Seriennummern. Rohscans und Exporte enthalten dagegen Passwörter und Netzwerkdaten und gehören nicht ins Repository.

## 6100: Messwerte

Speedwire-Abfrage `0x5100`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 263F | GridMs.TotW | AC-Seite › Netzmessungen Wechselrichter | S32 | W | 1 |  |  | – | Ben. | Ben. | Wirkleistung AC gesamt |
| 265F | GridMs.TotVAr | AC-Seite › Netzmessungen Wechselrichter | S32 | var | 1 |  |  | – | Ben. | Ben. |  |
| 295A | Bat.ChaStt | Batterie › Batterie | U32 | % | 1 |  |  | – | – | Ben. |  |
| 411E | Operation.HealthStt.Ok | Status › Betrieb › Gerätestatus | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 411F | Operation.HealthStt.Wrn | Status › Betrieb › Gerätestatus | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 4120 | Operation.HealthStt.Alm | Status › Betrieb › Gerätestatus | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 4166 | Operation.RmgTms | Status › Betrieb | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4180 | Operation.Evt.EvtNo | Status › Betrieb › Aktuelles Ereignis | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4635 |  |  | S32 |  |  |  |  | frei | – | – | PV-Leistung laut Energiezähler, nur bei zugeordnetem Zähler; STP SE liefert ihn nicht |
| 4636 | Metering.GridMs.TotWOut | AC-Seite › Messwerte › Netzmessungen Zähler | S32 | W | 1 |  |  | frei | Ben. | Ben. | Netzeinspeisung laut Energiezähler |
| 4637 | Metering.GridMs.TotWIn | AC-Seite › Messwerte › Netzmessungen Zähler | S32 | W | 1 |  |  | frei | Ben. | Ben. | Netzbezug laut Energiezähler |
| 4639 |  |  | S32 |  |  |  |  | frei | – | – |  |
| 4640 | GridMs.W.phsA | AC-Seite › Netzmessungen Wechselrichter › Wirkleistung | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4641 | GridMs.W.phsB | AC-Seite › Netzmessungen Wechselrichter › Wirkleistung | S32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 4642 | GridMs.W.phsC | AC-Seite › Netzmessungen Wechselrichter › Wirkleistung | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4648 | GridMs.PhV.phsA | AC-Seite › Netzmessungen Wechselrichter › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4649 | GridMs.PhV.phsB | AC-Seite › Netzmessungen Wechselrichter › Phasenspannungen | U32 | V | 0.01 |  |  | – | Ben. | Ben. |  |
| 464A | GridMs.PhV.phsC | AC-Seite › Netzmessungen Wechselrichter › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 464B | GridMs.PhV.phsA2B | AC-Seite › Netzmessungen Wechselrichter › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 464C | GridMs.PhV.phsB2C | AC-Seite › Netzmessungen Wechselrichter › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 464D | GridMs.PhV.phsC2A | AC-Seite › Netzmessungen Wechselrichter › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 464E | Metering.GridMs.TotPF | AC-Seite › Messwerte › Netzmessungen Zähler | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4650 |  |  |  | A | 0.001 |  |  | – | – | – | Phasenstrom L1, Alternative zu 4653; nicht an eigenen Geräten bestätigt |
| 4651 |  |  |  | A | 0.001 |  |  | – | – | – | Phasenstrom L2, Alternative zu 4654; nicht an eigenen Geräten bestätigt |
| 4652 |  |  |  | A | 0.001 |  |  | – | – | – | Phasenstrom L3, Alternative zu 4655; nicht an eigenen Geräten bestätigt |
| 4653 | GridMs.A.phsA | AC-Seite › Netzmessungen Wechselrichter › Phasenströme | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 4654 | GridMs.A.phsB | AC-Seite › Netzmessungen Wechselrichter › Phasenströme | S32 | A | 0.001 |  |  | – | Ben. | Ben. |  |
| 4655 | GridMs.A.phsC | AC-Seite › Netzmessungen Wechselrichter › Phasenströme | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 4657 | GridMs.Hz | AC-Seite › Netzmessungen Wechselrichter | U32 | Hz | 0.01 |  |  | – | Ben. | Ben. |  |
| 4665 | Metering.GridMs.A.phsA | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenströme | S32 | A | 0.001 |  |  | – | Ben. | Ben. |  |
| 4666 | Metering.GridMs.A.phsB | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenströme | S32 | A | 0.001 |  |  | – | Ben. | Ben. |  |
| 466B | Metering.GridMs.A.phsC | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenströme | S32 | A | 0.001 |  |  | – | Ben. | Ben. |  |
| 466C | Metering.GridMs.VA.phsA | AC-Seite › Messwerte › Netzmessungen Zähler › Scheinleistung | S32 | VA | 1 |  |  | – | Ben. | Ben. |  |
| 466D | Metering.GridMs.VA.phsB | AC-Seite › Messwerte › Netzmessungen Zähler › Scheinleistung | S32 | VA | 1 |  |  | – | Ben. | Ben. |  |
| 466E | Metering.GridMs.VA.phsC | AC-Seite › Messwerte › Netzmessungen Zähler › Scheinleistung | S32 | VA | 1 |  |  | – | Ben. | Ben. |  |
| 4677 | Metering.GridMs.PhV.phsC2A | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4678 | Metering.GridMs.PhV.phsA2B | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4679 | Metering.GridMs.PhV.phsB2C | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenspannungen | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4681 | Metering.GridMs.Hz | AC-Seite › Messwerte › Netzmessungen Zähler | U32 | Hz | 0.01 |  |  | – | Ben. | Ben. |  |
| 468F | Metering.GridMs.TotVA | AC-Seite › Messwerte › Netzmessungen Zähler | S32 | VA | 1 |  |  | – | Ben. | Ben. |  |
| 4699 | Metering.GridMs.TotPFEEI | AC-Seite › Messwerte › Netzmessungen Zähler | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 46C2 | PvGen.PvW | AC-Seite › PV Erzeugung | U32 |  | 1 |  |  | – | Ben. | – | PV-Leistung des Wechselrichters |
| 46C6 | EpsMs.Vol | AC-Seite › Notstrom-Messungen | U32 |  | 0.01 |  |  | – | – | Ben. |  |
| 46C7 | EpsMs.Amp | AC-Seite › Notstrom-Messungen | U32 |  | 0.001 |  |  | – | – | Ben. |  |
| 46C8 | EpsMs.Watt | AC-Seite › Notstrom-Messungen | U32 |  | 1 |  |  | – | – | Ben. |  |
| 46E5 | Metering.GridMs.PhV.phsA | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenspannungen | U32 | V | 0.01 |  |  | – | Ben. | Ben. |  |
| 46E6 | Metering.GridMs.PhV.phsB | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenspannungen | U32 | V | 0.01 |  |  | – | Ben. | Ben. |  |
| 46E7 | Metering.GridMs.PhV.phsC | AC-Seite › Messwerte › Netzmessungen Zähler › Phasenspannungen | U32 | V | 0.01 |  |  | – | Ben. | Ben. |  |
| 46E8 | Metering.GridMs.W.phsA | AC-Seite › Messwerte › Netzmessungen Zähler › Wirkleistung | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 46E9 | Metering.GridMs.W.phsB | AC-Seite › Messwerte › Netzmessungen Zähler › Wirkleistung | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 46EA | Metering.GridMs.W.phsC | AC-Seite › Messwerte › Netzmessungen Zähler › Wirkleistung | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 46EB | Metering.GridMs.WIn.phsA | AC-Seite › Messwerte › Netzmessungen Zähler › aufgenommene Wirkleistung | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 46EC | Metering.GridMs.WIn.phsB | AC-Seite › Messwerte › Netzmessungen Zähler › aufgenommene Wirkleistung | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 46ED | Metering.GridMs.WIn.phsC | AC-Seite › Messwerte › Netzmessungen Zähler › aufgenommene Wirkleistung | U32 | W | 1 |  |  | – | Ben. | Ben. |  |
| 46EE | Metering.GridMs.VAr.phsA | AC-Seite › Messwerte › Netzmessungen Zähler › Blindleistung | S32 | var | 1 |  |  | – | Ben. | Ben. |  |
| 46EF | Metering.GridMs.VAr.phsB | AC-Seite › Messwerte › Netzmessungen Zähler › Blindleistung | S32 | var | 1 |  |  | – | Ben. | Ben. |  |
| 46F0 | Metering.GridMs.VAr.phsC | AC-Seite › Messwerte › Netzmessungen Zähler › Blindleistung | S32 | var | 1 |  |  | – | Ben. | Ben. |  |
| 46F1 | Metering.GridMs.TotVAr | AC-Seite › Messwerte › Netzmessungen Zähler | S32 | var | 1 |  |  | – | Ben. | Ben. |  |
| 491F | Operation.BatCfgPrg | Batterie › Betrieb | U32 |  | 1 |  |  | – | – | Ben. |  |
| 4922 | Bat.TmpValMax | Batterie › Batterie | S32 | °C | 0.1 |  | 3 | – | – | Ben. |  |
| 4923 | Bat.TmpValMin | Batterie › Batterie | S32 | °C | 0.1 |  | 3 | – | – | Ben. |  |
| 4924 | Bat.ChakWhStt | Batterie › Batterie | U32 | kWh | 0.01 |  | 3 | – | – | Ben. |  |
| 493F | Cha.ActlBatVolSpt | Batterie › Ladung | U32 | V | 0.01 |  | 3 | – | – | Ben. |  |
| 495B | Bat.TmpVal | Batterie › Batterie | S32 | °C | 0.1 |  | 3 | – | – | Ben. |  |
| 495C | Bat.Vol | Batterie › Batterie | U32 | V | 0.01 |  | 3 | – | – | Ben. |  |
| 495D | Bat.Amp | Batterie › Batterie | S32 | A | 0.001 |  | 3 | – | – | Ben. |  |
| 4969 | BatChrg.CurBatCha | Batterie › Batterieladung | U32 | W | 1 |  |  | – | – | Ben. |  |
| 496A | BatDsch.CurBatDsch | Batterie › Batterieentladung | U32 | W | 1 |  |  | – | – | Ben. |  |
| 4983 | Bat.EnvTmp | Batterie › Batterie | S32 |  | 0.1 |  | 3 | – | – | Ben. |  |
| 498F | Bat.ChaSttArr | Batterie › Batterie | U32 | % | 1 |  | 3 | – | – | Ben. |  |
| 4991 | Bat.Diag.ActlCapacNomArr | Batterie › Batterie › Diagnose | U32 | % | 1 |  | 3 | – | – | Ben. |  |
| 4993 | BatChrg.CurBatChaArr | Batterie › Batterieladung | U32 | W | 1 |  | 3 | – | – | Ben. |  |
| 4994 | BatDsch.CurBatDschArr | Batterie › Batterieentladung | U32 | W | 1 |  | 3 | – | – | Ben. |  |
| 4A1E |  |  | U32 |  |  |  |  | frei | – | – |  |
| 4AB6 | Wl.SigPwr | Anlagenkommunikation › WLAN | U32 | % | 1 |  |  | – | Ben. | Ben. |  |
| 542D |  |  | U32 |  |  |  |  | frei | – | – |  |
| 5441 |  |  | U32 |  |  |  |  | frei | – | – |  |
| 571F | GridMs.TotW.Pv | AC-Seite › Netzmessungen Wechselrichter › Leistung | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6528 |  |  | S32 |  | 0.01 |  | 60 | – | Ben. | – |  |
| 6529 |  |  | S32 |  | 0.001 |  | 60 | – | Inst. | – |  |
| 652A |  |  | S32 |  | 1 |  | 60 | – | Inst. | – |  |
| 652B |  |  | S32 |  | 0.1 |  | 60 | – | Inst. | – |  |
| 652C |  |  | U32 |  | 1 |  | 60 | – | Inst. | – |  |
| 6531 |  |  | U32 |  | 1 |  |  | – | Inst. | – |  |
| 6532 |  |  | U32 |  | 1 |  |  | – | Inst. | – |  |
| 664F |  |  | U32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 6659 |  |  | U32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 665B |  |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 6660 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6661 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6662 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6667 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6668 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6669 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 666A |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 696E | Bat.Diag.ActlCapacNom | Batterie › Batterie › Diagnose | U32 | % | 1 |  |  | – | – | Ben. |  |

## 6102: Messwerte, erweitert

Speedwire-Abfrage `0x5102`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 254E | Isolation.FltA | DC-Seite › Isolationsüberwachung | S32 | A | 0.001 |  |  | – | Inst. | Inst. |  |
| 254F | Isolation.LeakRis | DC-Seite › Isolationsüberwachung | U32 | MOhm | 1 |  |  | – | Inst. | Inst. |  |
| 4935 | Bat.ChaVolSptDmd | Batterie › Batterie | U32 | V | 0.01 |  | 3 | – | – | Inst. |  |
| 4936 | Bat.DschVolSptDmd | Batterie › Batterie | U32 | V | 0.01 |  | 3 | – | – | Inst. |  |
| 4937 | Bat.ChaAmpSptDmd | Batterie › Batterie | U32 | A | 0.001 |  | 3 | – | – | Inst. |  |
| 4938 | Bat.DschAmpSptDmd | Batterie › Batterie | U32 | A | 0.001 |  | 3 | – | – | Inst. |  |
| 4939 | Bat.CelVolSum | Batterie › Batterie | U32 | V | 0.01 |  | 3 | – | – | Inst. |  |
| 493A | Bat.CelVolMin | Batterie › Batterie | U32 | V | 0.001 |  | 3 | – | – | Inst. |  |
| 493B | Bat.CelVolMax | Batterie › Batterie | U32 | V | 0.001 |  | 3 | – | – | Inst. |  |
| 4951 |  |  | U32 |  | 1 |  |  | – | – | Inst. |  |
| 497D |  |  | U32 |  | 1 |  |  | – | – | Inst. |  |
| 4981 | Bat.AvailBatChrg | Batterie › Batterie | U32 |  | 1 |  | 3 | – | – | Inst. |  |
| 4982 | Bat.AvailBatDsch | Batterie › Batterie | U32 |  | 1 |  | 3 | – | – | Inst. |  |
| 4986 |  |  | U32 |  | 0.01 |  | 3 | – | – | Inst. |  |
| 4987 |  |  | S32 |  | 1 |  | 3 | – | – | Inst. |  |
| 4988 |  |  | U32 |  | 0.01 |  | 3 | – | – | Inst. |  |
| 4989 |  |  | U32 |  | 0.01 |  | 3 | – | – | Inst. |  |
| 4992 |  |  | U32 |  | 1 |  | 3 | – | – | Inst. |  |
| 499B |  |  | U32 |  | 1 |  | 3 | – | – | Inst. |  |
| 4B2D |  |  | U32 |  | 1 |  |  | – | Inst. | Inst. |  |
| 693C |  |  | U32 |  | 1 |  | 3 | – | – | Inst. |  |

## 5200: Messwerte, zweite Abfrage (Alias zu 0x5100)

Speedwire-Abfrage `0x5200`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 263F | GridMs.TotW |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 265F | GridMs.TotVAr |  | S32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 295A | Bat.ChaStt |  | U32 |  | 1 |  |  | – | – | Ben. |  |
| 4634 |  |  | S32 |  |  |  |  | frei | – | – |  |
| 4635 |  |  | S32 |  |  |  |  | frei | – | – |  |
| 4636 | Metering.GridMs.TotWOut |  | S32 |  | 1 |  |  | frei | Ben. | Ben. |  |
| 4637 | Metering.GridMs.TotWIn |  | S32 |  | 1 |  |  | frei | Ben. | Ben. |  |
| 4639 |  |  | S32 |  |  |  |  | frei | – | – |  |
| 4640 | GridMs.W.phsA |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4641 | GridMs.W.phsB |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4642 | GridMs.W.phsC |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4648 | GridMs.PhV.phsA |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4649 | GridMs.PhV.phsB |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 464A | GridMs.PhV.phsC |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 464B | GridMs.PhV.phsA2B |  | U32 |  | 0.01 |  |  | – | – | Ben. |  |
| 464C | GridMs.PhV.phsB2C |  | U32 |  | 0.01 |  |  | – | – | Ben. |  |
| 464D | GridMs.PhV.phsC2A |  | U32 |  | 0.01 |  |  | – | – | Ben. |  |
| 464E | Metering.GridMs.TotPF |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4653 | GridMs.A.phsA |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 4654 | GridMs.A.phsB |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 4655 | GridMs.A.phsC |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 4657 | GridMs.Hz |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4665 | Metering.GridMs.A.phsA |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 4666 | Metering.GridMs.A.phsB |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 466B | Metering.GridMs.A.phsC |  | S32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 466C | Metering.GridMs.VA.phsA |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 466D | Metering.GridMs.VA.phsB |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 466E | Metering.GridMs.VA.phsC |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 4677 | Metering.GridMs.PhV.phsC2A |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4678 | Metering.GridMs.PhV.phsA2B |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4679 | Metering.GridMs.PhV.phsB2C |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 4681 | Metering.GridMs.Hz |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 468F | Metering.GridMs.TotVA |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46C2 | PvGen.PvW |  | U32 |  | 1 |  |  | – | Ben. | – |  |
| 46E5 | Metering.GridMs.PhV.phsA |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 46E6 | Metering.GridMs.PhV.phsB |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 46E7 | Metering.GridMs.PhV.phsC |  | U32 |  | 0.01 |  |  | – | Ben. | Ben. |  |
| 46E8 | Metering.GridMs.W.phsA |  | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46E9 | Metering.GridMs.W.phsB |  | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46EA | Metering.GridMs.W.phsC |  | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46EB | Metering.GridMs.WIn.phsA |  | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46EC | Metering.GridMs.WIn.phsB |  | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46ED | Metering.GridMs.WIn.phsC |  | U32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46EE | Metering.GridMs.VAr.phsA |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46EF | Metering.GridMs.VAr.phsB |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46F0 | Metering.GridMs.VAr.phsC |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 46F1 | Metering.GridMs.TotVAr |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 495B | Bat.TmpVal |  | S32 |  | 0.1 |  | 3 | – | – | Ben. |  |
| 495C | Bat.Vol |  | U32 |  | 0.01 |  | 3 | – | – | Ben. |  |
| 495D | Bat.Amp |  | S32 |  | 0.001 |  | 3 | – | – | Ben. |  |
| 4969 | BatChrg.CurBatCha |  | U32 |  | 1 |  |  | – | – | Ben. |  |
| 496A | BatDsch.CurBatDsch |  | U32 |  | 1 |  |  | – | – | Ben. |  |
| 4983 | Bat.EnvTmp |  | S32 |  | 0.1 |  | 3 | – | – | Ben. |  |
| 498F | Bat.ChaSttArr |  | U32 |  | 1 |  | 3 | – | – | Ben. |  |
| 4991 | Bat.Diag.ActlCapacNomArr |  | U32 |  | 1 |  | 3 | – | – | Ben. |  |
| 4993 | BatChrg.CurBatChaArr |  | U32 |  | 1 |  | 3 | – | – | Ben. |  |
| 4994 | BatDsch.CurBatDschArr |  | U32 |  | 1 |  | 3 | – | – | Ben. |  |
| 4E3D |  |  | S32 |  |  |  |  | frei | – | – |  |
| 571F | GridMs.TotW.Pv |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6528 |  |  | S32 |  | 0.01 |  | 60 | – | Inst. | – |  |
| 6529 |  |  | S32 |  | 0.001 |  | 60 | – | Inst. | – |  |
| 652A |  |  | S32 |  | 1 |  | 60 | – | Inst. | – |  |
| 652B |  |  | S32 |  | 0.1 |  | 60 | – | Inst. | – |  |
| 652C |  |  | U32 |  | 1 |  | 60 | – | Inst. | – |  |
| 664F |  |  | U32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 6659 |  |  | U32 |  | 0.001 |  |  | – | Ben. | Ben. |  |
| 665B |  |  | S32 |  | 0.001 |  |  | – | – | Ben. |  |
| 6660 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6661 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6662 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6667 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6668 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 6669 |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 666A |  |  | S32 |  | 1 |  |  | – | Ben. | Ben. |  |
| 696E | Bat.Diag.ActlCapacNom |  | U32 |  | 1 |  |  | – | – | Ben. |  |

## 6380: DC-Messwerte je String

Speedwire-Abfrage `0x5380`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 251E | DcMs.Watt | DC-Seite › DC Messungen | S32 |  | 1 |  | 2 | – | Ben. | – | DC-Leistung je String (Klasse = String) |
| 451E |  |  |  | W | 1 |  |  | – | – | – | DC-Leistung je String, Alternative zu 251E; nicht an eigenen Geräten bestätigt |
| 451F | DcMs.Vol | DC-Seite › DC Messungen | S32 |  | 0.01 |  | 2 | – | Ben. | – | DC-Spannung je String |
| 4521 | DcMs.Amp | DC-Seite › DC Messungen | S32 |  | 0.001 |  | 2 | – | Ben. | – | DC-Strom je String |

## 6180: Status

Speedwire-Abfrage `0x5180`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 2148 | Operation.Health | Status › Betrieb | Auswahl |  |  | 307 Ok |  | frei | Ben. | Ben. |  |
| 4128 | Operation.OpStt | Status › Betrieb | Auswahl |  |  | 303 Aus, 569, 1295 Standby, 1795 |  | – | Ben. | Ben. |  |
| 4129 | Upd.Stt | Status › Update | Auswahl |  |  | 302, 3179, 3180, 3181, 3182 |  | – | Ben. | Ben. |  |
| 4149 | Operation.Evt.Msg | Status › Betrieb › Aktuelles Ereignis | Auswahl |  |  | 886 keine |  | – | Ben. | Ben. |  |
| 414A | Operation.Evt.Prio | Status › Betrieb › Aktuelles Ereignis | Auswahl |  |  | 336, 337, 338, 887 keine |  | – | Ben. | Ben. |  |
| 414B | Operation.Evt.Dsc | Status › Betrieb › Aktuelles Ereignis | Auswahl |  |  | 885 keine |  | – | Ben. | Ben. |  |
| 414C | Operation.Inverter.Health | Status › Betrieb › Wechselrichter | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 |  | – | Ben. | Ben. |  |
| 414D | Operation.Bat.Health | Status › Betrieb › Batterie | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 | 3 | – | – | Ben. |  |
| 414E | Operation.Bat.TmpHealth | Status › Betrieb › Batterie | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 | 3 | – | – | Ben. |  |
| 4164 | Operation.GriSwStt | Status › Betrieb | Auswahl |  |  | 51, 311 Offen |  | – | Ben. | Ben. |  |
| 4165 | Operation.DrtStt | Status › Betrieb | Auswahl |  |  | 557, 884 nicht aktiv, 1705, 3520, 3554, 3556, 4560, 4561 | 2 | – | Ben. | Ben. |  |
| 4169 | Operation.RstrLokStt | Status › Betrieb | Auswahl |  |  | 257, 1655, 1690, 2386, 2387, 2388, 2389, 2390, 2490, 3165, 3166, 3167, 4553, 4570 | 2 | – | Ben. | Ben. |  |
| 463C |  |  | Auswahl |  |  |  |  | frei | – | – |  |
| 463D |  |  | Auswahl |  |  |  |  | frei | – | – |  |
| 463E |  |  | Auswahl |  |  |  |  | frei | – | – |  |
| 465A | GridMs.TotPFExt | AC-Seite › Netzmessungen Wechselrichter | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt |  | – | – | Inst. |  |
| 46A6 | Operation.PvGriConn | AC-Seite › Betrieb | Auswahl |  |  | 1779, 1780, 1781 |  | – | Ben. | – |  |
| 46A7 | Operation.CsmpGriConnStt | AC-Seite › Betrieb | Auswahl |  |  | 303 Aus, 1461, 1463, 1855 |  | – | – | Ben. |  |
| 495E | Bat.OpStt | Batterie › Batterie | Auswahl |  |  | 303 Aus, 2291, 2292, 2293 Batterie entladen |  | – | – | Ben. |  |
| 4A2C | Metering.Mb.EnMtrTyp | Anlagenkommunikation › Messwerte › Modbus | Auswahl |  |  | 302, 9327 SMA Energy Meter, 9375, 9376, 9437, 19043 |  | – | Ben. | Ben. |  |
| 4A2E | Metering.Mb.Health | Anlagenkommunikation › Messwerte › Modbus | Auswahl |  |  | 302, 307 Ok, 1719 |  | – | Ben. | Ben. |  |
| 4A5A |  |  | U32 |  |  |  |  | frei | – | – |  |
| 4A64 | Wl.SoftAcsConnStt | Anlagenkommunikation › WLAN | Auswahl |  |  | 303 Aus, 307 Ok, 3426 |  | – | Ben. | Ben. |  |
| 4A96 | Spdwr.ComSocA.Stt | Anlagenkommunikation › Speedwire › SMACOM A | Auswahl |  |  | 35, 307 Ok, 455, 1725 Keine Verbindung |  | – | Ben. | Ben. |  |
| 4A97 | Spdwr.ComSocA.ConnSpd | Anlagenkommunikation › Speedwire › SMACOM A | Auswahl |  |  | 302, 1720, 1721 100 Mbit/s |  | – | Ben. | Ben. |  |
| 4A98 | Spdwr.ComSocB.Stt | Anlagenkommunikation › Speedwire › SMACOM B | Auswahl |  |  | 35, 307 Ok, 455, 1725 Keine Verbindung |  | – | – | Ben. |  |
| 4A99 | Spdwr.ComSocB.ConnSpd | Anlagenkommunikation › Speedwire › SMACOM B | Auswahl |  |  | 302, 1720, 1721 100 Mbit/s |  | – | – | Ben. |  |
| 4A9A | Spdwr.ActlIp | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4A9B | Spdwr.ActlSnetMsk | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4A9C | Spdwr.ActlGwIp | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4A9D | Spdwr.ActlDnsSrvIp | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4AAA | Metering.MsSpdwr.Health | Anlagenkommunikation › Messwerte › Zähler an Speedwire | Auswahl |  |  | 307 Ok, 1719 |  | – | Ben. | Ben. |  |
| 4AB7 | Wl.ActlIp | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4AB8 | Wl.ActlSnetMsk | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4AB9 | Wl.ActlGwIp | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4ABA | Wl.ActlDnsSrvIp | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 4ABB | Wl.AcqStt | Anlagenkommunikation › WLAN | Auswahl |  |  | 3366 Kein Scan durchgeführt, 3367, 3368, 3369 |  | – | Ben. | Ben. |  |
| 4ABC | Wl.ConnStt | Anlagenkommunikation › WLAN | Auswahl |  |  | 303 Aus, 307 Ok, 1725 Keine Verbindung, 2130, 3325, 3426 |  | – | Ben. | Ben. |  |
| 4ABD | Wl.AntMod | Anlagenkommunikation › WLAN | Auswahl |  |  | 3326 Interne Antenne, 3327 |  | – | – | Ben. |  |
| 4B1E | WebConn.Stt | Externe Kommunikation › Webconnect | Auswahl |  |  | 303 Aus, 307 Ok, 1719, 1725 Keine Verbindung, 2032, 2033, 2034, 2039, 2085, 2130, 2156 | 2 | – | Ben. | Ben. |  |
| 511E | Operation.CmpBUC.Health | Gerätekomponenten › Betrieb › Backup-Controller | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 |  | – | – | Ben. |  |
| 511F | Operation.CmpBIM.Health | Gerätekomponenten › Betrieb › Batteriekommunikationsmodul | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 |  | – | – | Ben. |  |
| 521E |  |  |  |  |  |  |  | – | – | – |  |
| 6524 |  |  | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 | 60 | – | Ben. | – |  |
| 6525 |  |  | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 |  | – | Inst. | – |  |
| 6526 |  |  | Auswahl |  |  | 35, 303 Aus, 307 Ok, 455 | 4 | – | Inst. | – |  |
| 653A |  |  | Auswahl |  |  | 302, 307 Ok, 455, 802 |  | – | Inst. | – |  |
| 671E |  |  | Auswahl |  |  | 27 Sondereinstellung, 7584 [DE] VDE-AR-N4105:2018 Erzeuger >4,6 kVA, 7585, 7586, 7587 [DE] VDE-AR-N4105:2018 Speicher ≤ 4,6kVA, 7590, 7592, 7594, 7595, 7599, 7600, 7602, 7603, 7606, 7607, 7610, 7612, 7615, 7625, 7633, 7636, 7658, 7661, 7662, 7663, 7664, 7688, 7693 | 3 | – | Ben. | Ben. |  |

## 6182: Status, erweitert

Speedwire-Abfrage `0x5182`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 412A | Operation.StandbyStt | Status › Betrieb | Auswahl |  |  | 1393, 1394, 2531 Energiesparmodus |  | – | Inst. | Inst. |  |
| 412B | Operation.RunStt | Status › Betrieb | Auswahl |  |  | 235, 295 MPP, 443, 1463, 1469, 1855, 2119 |  | – | Inst. | Inst. |  |
| 4370 | Bck.SwStt | Gerät › Backup | Auswahl |  |  | 303 Aus, 308 Ein | 7 | – | – | Inst. |  |
| 493D | Operation.BatCfgStt | Batterie › Betrieb | Auswahl |  |  | 803 inaktiv, 5292, 5293, 5296 |  | – | – | Inst. |  |
| 493E | Operation.BIMComStt | Batterie › Betrieb | Auswahl |  |  | 46, 5290, 5296, 5305 Batterie A, 5306, 5307, 5311 | 8 | – | – | Inst. |  |
| 4956 | Bat.ChaCtlComAval | Batterie › Batterie | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | – | Inst. |  |
| 4976 | BatUsDm.Stt | Batterie › Nutzungsbereiche | Auswahl |  |  | 2614, 2615, 2616 Ersatzstrombereich, 2617, 2618 |  | – | – | Inst. |  |
| 497F | Operation.CmpBMS.OpStt | Batterie › Betrieb › Batteriemanagementsystem | Auswahl |  |  | 71, 388 Status Betrieb, 704, 898, 1295 Standby | 3 | – | – | Inst. |  |
| 4984 |  |  | Auswahl |  |  | 303 Aus, 308 Ein | 3 | – | – | Inst. |  |
| 4985 |  |  | Auswahl |  |  | 1129 Ja, 1130 Nein | 3 | – | – | Inst. |  |
| 498A |  |  | Auswahl |  |  | 388 Status Betrieb, 1295 Standby | 3 | – | – | Inst. |  |
| 4A9E | Spdwr.ComSocA.DpxMode | Anlagenkommunikation › Speedwire › SMACOM A | Auswahl |  |  | 302, 1726, 1727 Vollduplex |  | – | Inst. | Inst. |  |
| 4A9F | Spdwr.ComSocB.DpxMode | Anlagenkommunikation › Speedwire › SMACOM B | Auswahl |  |  | 302, 1726, 1727 Vollduplex |  | – | – | Inst. |  |
| 5222 | Operation.VArCtl.VArModAct | Anlagen- und Gerätesteuerung › Betrieb › Blindleistungsverfahren | Auswahl |  |  | 4396, 4397, 4398 Blindleistungsverfahren bei Nullwirkleistung |  | – | Inst. | Inst. |  |
| 5224 | Operation.VArCtl.VArModStt | Anlagen- und Gerätesteuerung › Betrieb › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1070, 1071, 1072, 1073, 1074, 1075, 1076, 4562 | 2 | – | Inst. | Inst. |  |
| 523C | Operation.WMaxLimSrc | Anlagen- und Gerätesteuerung › Betrieb | Auswahl |  |  | 302, 2357, 4554, 4555, 4556, 4557 |  | – | Inst. | Inst. | Quelle der aktiven Obergrenze (z. B. Kommunikation) |
| 523D | Operation.WMinLimSrc | Anlagen- und Gerätesteuerung › Betrieb | Auswahl |  |  | 302, 2357, 4555, 4558, 4559 |  | – | Inst. | Inst. | Quelle der aktiven Untergrenze |
| 6369 | MltFncSw.Stt | Gerät › Multifunktionsrelais | Auswahl |  |  | 303 Aus, 308 Ein |  | – | – | Inst. |  |

## 6400: Zähler (64 bit)

Speedwire-Abfrage `0x5400`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 2601 | Metering.TotWhOut | AC-Seite › Messwerte | U64 | Wh | 1 |  |  | frei | Ben. | Ben. |  |
| 2622 | Metering.DyWhOut | AC-Seite › Messwerte | U64 | Wh | 1 |  |  | – | Ben. | Ben. |  |
| 461F | Metering.TotWhIn | AC-Seite › Messwerte | U64 | Wh | 1 |  |  | – | – | Ben. |  |
| 4623 |  |  | U64 |  |  |  |  | frei | – | – |  |
| 4624 | Metering.GridMs.TotWhOut | AC-Seite › Messwerte › Netzmessungen Zähler | U64 | Wh | 1 |  |  | frei | Ben. | Ben. |  |
| 4625 | Metering.GridMs.TotWhIn | AC-Seite › Messwerte › Netzmessungen Zähler | U64 | Wh | 1 |  |  | frei | Ben. | Ben. |  |
| 4626 |  |  | U64 |  |  |  |  | frei | – | – |  |
| 4629 |  |  | U64 |  |  |  |  | frei | – | – |  |
| 462E | Metering.TotOpTms | AC-Seite › Messwerte | U64 |  | 1 |  |  | – | Ben. | Ben. |  |
| 462F | Metering.TotFeedTms | AC-Seite › Messwerte | U64 |  | 1 |  |  | – | Ben. | Ben. |  |
| 463A |  |  | U64 | Wh | 1 |  |  | – | – | – | Batterieladung gesamt; nicht an eigenen Geräten bestätigt |
| 463B |  |  | U64 | Wh | 1 |  |  | – | – | – | Batterieentladung gesamt; nicht an eigenen Geräten bestätigt |
| 4691 | Metering.GridMs.AbsWhOut | AC-Seite › Messwerte › Netzmessungen Zähler | U64 | Wh | 1 |  |  | – | Ben. | Ben. |  |
| 4692 | Metering.GridMs.AbsWhIn | AC-Seite › Messwerte › Netzmessungen Zähler | U64 | Wh | 1 |  |  | – | Ben. | Ben. |  |
| 46C3 | PvGen.PvWh | AC-Seite › PV Erzeugung | U64 | Wh | 1 |  |  | – | Ben. | – | PV-Ertrag des Wechselrichters |
| 4967 | BatChrg.BatChrg | Batterie › Batterieladung | U64 | Wh | 1 |  |  | – | – | Ben. |  |
| 4968 | BatDsch.BatDsch | Batterie › Batterieentladung | U64 | Wh | 1 |  |  | – | – | Ben. |  |
| 4995 | BatChrg.BatChrgArr | Batterie › Batterieladung | U64 | Wh | 1 |  | 3 | – | – | Ben. |  |
| 4996 | BatDsch.BatDschArr | Batterie › Batterieentladung | U64 | Wh | 1 |  | 3 | – | – | Ben. |  |
| 4997 | BatDsch.ActBatDschArr | Batterie › Batterieentladung | U64 |  | 1 |  | 3 | – | – | Ben. |  |
| 4998 | BatChrg.ActBatChrgArr | Batterie › Batterieladung | U64 |  | 1 |  | 3 | – | – | Ben. |  |
| 618C |  |  | U64 |  | 1 |  |  | – | Ben. | Ben. |  |

## 6402: Zähler, erweitert

Speedwire-Abfrage `0x5402`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 4966 | Bat.OpTms | Batterie › Batterie | U64 |  | 1 |  | 3 | – | – | Inst. |  |
| 618D |  |  | U64 |  | 1 |  |  | – | Inst. | Inst. |  |
| 666F |  |  | U64 |  | 1 |  |  | – | Inst. | Inst. |  |

## 6800: Parameter

Speedwire-Abfrage `0x5800`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 811F |  |  | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 821E | Nameplate.Location | Typenschild › Typenschild | Text |  |  |  |  | frei | Ben. | Ben. |  |
| 821F | Nameplate.MainModel | Typenschild › Typenschild | Auswahl |  |  | 8001 Solar-Wechselrichter, 8007 Batterie-Wechselrichter, 8128 |  | frei | Ben. | Ben. |  |
| 8220 | Nameplate.Model | Typenschild › Typenschild | Auswahl |  |  | 9343, 9344, 9345 SUNNY TRIPOWER 5.0, 9346, 9356 SBS3.7-10, 9358, 9359, 9360, 9361, 9362, 9366 |  | frei | Ben. | Ben. |  |
| 8221 |  |  | Auswahl |  |  | 601, 605, 606, 607, 609, 610, 611, 617, 618, 623, 632, 633, 634, 635, 636, 637, 639, 640, 641, 642, 643, 647, 648, 649, 651 | 3 | frei | Ben. | Ben. |  |
| 8225 | Nameplate.ARtg | Typenschild › Typenschild | U32 | A | 0.001 | PV: 4.3 … 9.1; SBS: 0 … 26 |  | – | Ben. | Ben. |  |
| 8228 | Nameplate.PkgUpdAval | Typenschild › Typenschild | Auswahl |  |  | 302, 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 822B | Nameplate.Vendor | Typenschild › Typenschild | Auswahl |  |  | 461 SMA |  | frei | Ben. | Ben. |  |
| 8234 | Nameplate.PkgRev | Typenschild › Typenschild | U32 |  | 1 | PV: 0 … 4.29497e+09; SBS: 0 … 4.29497e+09; SHM: 4.29497e+09 … 4.29497e+09 |  | frei | Ben. | Ben. |  |
| 824B | Inverter.WMaxInRtg | Typenschild › Wechselrichter | S32 | W | 1 | PV: -150 … -150; SBS: -3680 … -3680 |  | – | Ben. | Ben. |  |
| 824E | Inverter.VArMaxQ1Rtg | Typenschild › Wechselrichter | S32 | var | 1 | PV: 3000 … 3000; SBS: 2208 … 2208 |  | – | Ben. | Ben. |  |
| 824F | Inverter.VArMaxQ2Rtg | Typenschild › Wechselrichter | S32 | var | 1 | PV: 3000 … 3000; SBS: 2208 … 2208 |  | – | Ben. | Ben. |  |
| 8250 | Inverter.VArMaxQ3Rtg | Typenschild › Wechselrichter | S32 | var | 1 | PV: -3000 … -3000; SBS: -2208 … -2208 |  | – | Ben. | Ben. |  |
| 8251 | Inverter.VArMaxQ4Rtg | Typenschild › Wechselrichter | S32 | var | 1 | PV: -3000 … -3000; SBS: -2208 … -2208 |  | – | Ben. | Ben. |  |
| 8252 | Inverter.PFMinQ1Rtg | Typenschild › Wechselrichter | U32 |  | 0.0001 | 0.4 … 0.4 |  | – | Ben. | Ben. |  |
| 8253 | Inverter.PFMinQ2Rtg | Typenschild › Wechselrichter | U32 |  | 0.0001 | 0.4 … 0.4 |  | – | Ben. | Ben. |  |
| 8254 | Inverter.PFMinQ3Rtg | Typenschild › Wechselrichter | U32 |  | 0.0001 | 0.4 … 0.4 |  | – | Ben. | Ben. |  |
| 8255 | Inverter.PFMinQ4Rtg | Typenschild › Wechselrichter | U32 |  | 0.0001 | 0.4 … 0.4 |  | – | Ben. | Ben. |  |
| 8256 | Inverter.VAMaxOutRtg | Typenschild › Wechselrichter | U32 | VA | 1 | PV: 5000 … 5000; SBS: 3680 … 3680 |  | – | Ben. | Ben. |  |
| 8257 | Inverter.VAMaxInRtg | Typenschild › Wechselrichter | U32 | VA | 1 | PV: 5000 … 5000; SBS: 3680 … 3680 |  | – | Ben. | Ben. |  |
| 8319 | DcCfg.PanLevCtl.RSSFnc | Gerät › DC Einstellungen › PV-Modul Steuerung | Auswahl |  |  | 4145, 4146, 4154, 4289 |  | – | Ben. | – |  |
| 831E | Operation.OpMod | Gerät › Betrieb | Auswahl |  |  | 381, 1467 Start |  | – | Ben. | Ben. |  |
| 832A | Inverter.WLim | Gerät › Wechselrichter | U32 | W | 1 | PV: 5000 … 5000; SBS: 3680 … 3680 |  | – | Ben. | Ben. | Abregelung: feste Wirkleistungsgrenze |
| 8337 | SelfCsmp.BatChaSttMin | Gerät › Eigenverbrauch | S32 | % | 1 | 0 … 100 | 3 | – | – | Ben. |  |
| 8343 | Operation.GrnLedWInd | Gerät › Betrieb | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Ben. | – |  |
| 8344 | Operation.CtrlType | Gerät › Betrieb | Auswahl |  |  | 295 MPP, 443 |  | – | Ben. | – |  |
| 836E | DtTm.TmSynIsOn | Gerät › Zeiteinstellungen | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 836F | DtTm.TmSyn | Gerät › Zeiteinstellungen | Auswahl |  |  | 1146 |  | – | Ben. | Ben. |  |
| 8378 | CntrySettings.Lang | Gerät › Ländereinstellungen | Auswahl |  |  | 777 Deutsch, 778, 779, 780, 781, 782, 783, 784, 785, 786, 796, 797, 798, 799 | 2 | – | Ben. | Ben. |  |
| 838B | DtTm.DlSvIsOn | Gerät › Zeiteinstellungen | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 838C | DtTm.SetDlSvTm | Gerät › Zeiteinstellungen | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 838D | DtTm.TmZn | Gerät › Zeiteinstellungen | Auswahl |  |  | 9499 (UTC-AUTO) Automatisch über SMA Protokoll, 9500, 9501, 9502, 9503, 9504, 9505, 9506, 9507, 9508, 9509, 9511, 9512, 9513, 9514, 9515, 9516, 9517, 9518, 9519, 9520, 9522, 9523, 9524, 9525, 9528, 9529, 9530, 9531, 9532, 9533, 9534, 9535, 9536, 9537, 9538, 9539, 9541, 9542, 9543, 9544, 9545, 9546, 9547, 9549, 9551, 9552, 9553, 9554, 9555, 9556, 9557, 9558, 9559, 9560, 9561, 9562, 9563, 9565, 9566, 9567, 9568, 9569, 9570, 9571, 9572, 9573, 9574, 9575, 9576, 9577, 9578, 9579, 9580, 9581, 9582, 9583, 9584, 9586, 9587, 9588, 9589, 9590, 9591, 9592, 9593, 9594, 9595, 9596, 9597, 9598 | 12 | – | Ben. | Ben. |  |
| 838F | DtTm.NtpSrv | Gerät › Zeiteinstellungen | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8395 | Upd.AutoUpdIsOn | Gerät › Update | Auswahl |  |  | 1129 Ja, 1130 Nein |  | frei | Ben. | Ben. |  |
| 8397 | Upd.AvalChkIstl | Gerät › Update | Auswahl |  |  | 1146 |  | frei | Ben. | Ben. |  |
| 83AA | MltFncSw.OpMode | Gerät › Multifunktionsrelais | Auswahl |  |  | 258, 1341, 1342, 1343, 1349 Steuerung über Kommunikation, 1359 |  | – | – | Ben. | Multifunktionsrelais, keine Batteriesteuerung |
| 83AB | MltFncSw.SelfCsmp.MinOnTmm | Gerät › Multifunktionsrelais › Eigenverbrauch | U32 | min | 1 | 1 … 1440 |  | – | – | Ben. |  |
| 83AC | MltFncSw.SelfCsmp.MinOnPwr | Gerät › Multifunktionsrelais › Eigenverbrauch | U32 | W | 1 | 100 … 3680 |  | – | – | Ben. |  |
| 83AD | MltFncSw.SelfCsmp.MinOnPwrTmm | Gerät › Multifunktionsrelais › Eigenverbrauch | U32 | min | 1 | 0 … 1440 |  | – | – | Ben. |  |
| 83AE | MltFncSw.ComCtl.Stt | Gerät › Multifunktionsrelais › Steuerung über Kommunikation | Auswahl |  |  | 303 Aus, 308 Ein |  | – | – | Ben. |  |
| 83AF | MltFncSw.BatCha.MinOnPwr | Gerät › Multifunktionsrelais › Batteriebank | U32 | W | 1 | 100 … 3680 |  | – | – | Ben. |  |
| 83B0 | MltFncSw.BatCha.MinReconTmm | Gerät › Multifunktionsrelais › Batteriebank | U32 | min | 1 | 1 … 1440 |  | – | – | Ben. |  |
| 841E | Acs.PwdUsr | Benutzerrechte › Zugangskontrolle | Text |  |  |  |  | – | Ben. | Ben. | Passwort Benutzer, nicht auslesen |
| 8423 | Acs.Yap.SvcIsAllwd | Benutzerrechte › Zugangskontrolle › PUK 2.0 | Auswahl |  |  | 1130 Nein, 5101, 5102 |  | – | Ben. | Ben. |  |
| 8424 | Acs.Yap.SvcAllwdDt | Benutzerrechte › Zugangskontrolle › PUK 2.0 | U32 |  | 1 | 3.15533e+08 … 4.10244e+09 |  | – | Ben. | Ben. |  |
| 8521 | DcCfg.PanLevCtl.SerNum | DC-Seite › DC Einstellungen › PV-Modul Steuerung | Text |  |  |  |  | – | Ben. | – |  |
| 8522 | DcCfg.PanLevCtl.PlntId | DC-Seite › DC Einstellungen › PV-Modul Steuerung | S32 |  | 1 | -1 … 2.14748e+09 |  | – | Ben. | – |  |
| 8523 | DcCfg.PanLevCtl.SwRev | DC-Seite › DC Einstellungen › PV-Modul Steuerung | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Ben. | – |  |
| 8524 |  |  | Text |  |  |  | 4 | – | Ben. | – |  |
| 8525 |  |  | Text |  |  |  | 60 | – | Ben. | – |  |
| 8526 |  |  | Text |  |  |  | 60 | – | Inst. | – |  |
| 8527 |  |  | Auswahl |  |  | 302, 4070, 4071 | 10 | – | Inst. | – |  |
| 8528 |  |  | Auswahl |  |  | 302, 9368, 9369, 9370, 9371, 9372, 9373, 9374 | 120 | – | Inst. | – |  |
| 8529 |  |  | Text |  |  |  | 10 | – | Inst. | – |  |
| 852A | Plnt.DcWRtg | DC-Seite › Anlage | U32 | W | 1 | 0 … 500000 |  | – | Inst. | Ben. |  |
| 852E |  |  | U32 |  | 1 | 0 … 60 | 10 | – | Inst. | – |  |
| 852F |  |  | U32 |  | 1 | 0 … 60 | 10 | – | Inst. | – |  |
| 8530 | DcCfg.PanLevCtl.Model | DC-Seite › DC Einstellungen › PV-Modul Steuerung | Auswahl |  |  | 302, 4155 |  | – | Inst. | – |  |
| 8531 |  |  | Auswahl |  |  | 302, 9394, 9395 | 4 | – | Inst. | – |  |
| 8532 |  |  | Text |  |  |  | 4 | – | Inst. | – |  |
| 8533 |  |  | Text |  |  |  | 60 | – | Inst. | – |  |
| 8534 |  |  | U32 |  | 1 | 0 … 3 |  | – | Inst. | – |  |
| 8536 |  |  | Text |  |  |  | 60 | – | Inst. | – |  |
| 8537 |  |  | Text |  |  |  | 4 | – | Inst. | – |  |
| 855C | DcCfg.MPPShdw.IsOn | DC-Seite › DC Einstellungen › SMA ShadeFix | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | – |  |
| 86A3 | PvGen.PvWhSet | AC-Seite › PV Erzeugung | U32 | kWh | 1 | 0 … 4e+06 |  | – | Ben. | – |  |
| 86A4 | Operation.BckOpModPv | AC-Seite › Betrieb | Auswahl |  |  | 303 Aus, 308 Ein |  | – | – | Ben. |  |
| 871E | GridGuard.Cntry | Netzüberwachung › Netzüberwachung | Auswahl |  |  | 27 Sondereinstellung, 7584 [DE] VDE-AR-N4105:2018 Erzeuger >4,6 kVA, 7585, 7586, 7587 [DE] VDE-AR-N4105:2018 Speicher ≤ 4,6kVA, 7590, 7592, 7594, 7595, 7599, 7600, 7602, 7603, 7606, 7607, 7610, 7612, 7615, 7625, 7633, 7636, 7658, 7661, 7662, 7663, 7664, 7688, 7693 | 3 | – | Ben. | Ben. |  |
| 8937 | Bat.CapacRtgWh | Batterie › Batterie | U32 | Wh | 1 | 0 … 4.29497e+09 |  | – | – | Ben. |  |
| 893B | Bat.Typ | Batterie › Batterie | Auswahl |  |  | 1785 Lithium-Ionen (Li-Ion) |  | – | – | Ben. |  |
| 8948 | Bat.CapacRtgWhArr | Batterie › Batterie | U32 | Wh | 1 | 0 … 4.29497e+09 | 3 | – | – | Ben. |  |
| 8A29 | Metering.EnMtrTyp | Anlagenkommunikation › Messwerte | Auswahl |  |  | 302, 9327 SMA Energy Meter, 9375, 9376, 9437, 19043 |  | – | Ben. | Ben. |  |
| 8A2A | Metering.EnMtrARtg | Anlagenkommunikation › Messwerte | U32 |  | 1 | 5 … 1500 |  | – | Ben. | Ben. |  |
| 8A2B | Metering.Mb.EnMtrSerNumTxt | Anlagenkommunikation › Messwerte › Modbus | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A32 | Metering.Mb.SwRev | Anlagenkommunikation › Messwerte › Modbus | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A33 |  |  | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8A4C | Wl.IsOn | Anlagenkommunikation › WLAN | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8A4D | Wl.SoftAcsIsOn | Anlagenkommunikation › WLAN | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8A51 | Wl.DoWPS | Anlagenkommunikation › WLAN | Auswahl |  |  | 1146 |  | – | Ben. | Ben. |  |
| 8A52 | Wl.AutoCfgIsOn | Anlagenkommunikation › WLAN | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8A53 | Wl.Ip | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A54 | Wl.SnetMsk | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A55 | Wl.GwIp | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A56 | Wl.DnsSrvIp | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A58 | Wl.AntSet | Anlagenkommunikation › WLAN | Auswahl |  |  | 1438 Automatik, 3326 Interne Antenne, 3327 |  | – | – | Ben. |  |
| 8A59 | Wl.Sec.Ssid | Anlagenkommunikation › WLAN › Sicherheit | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A5A | Wl.Sec.Psk | Anlagenkommunikation › WLAN › Sicherheit | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8A5B | Wl.Sec.Cry | Anlagenkommunikation › WLAN › Sicherheit | Auswahl |  |  | 3323, 3324 WPA2, 5421 |  | – | Ben. | Ben. |  |
| 8A77 | Spdwr.Cry | Anlagenkommunikation › Speedwire | Auswahl |  |  | 4330 unverschlüsselt, 4331, 4332 |  | – | Ben. | Ben. |  |
| 8A8A | Spdwr.AutoCfgIsOn | Anlagenkommunikation › Speedwire | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8AA1 | Metering.MsSpdwr.MsCyc | Anlagenkommunikation › Messwerte › Zähler an Speedwire | Auswahl |  |  | 303 Aus, 673, 674, 675, 1438 Automatik |  | – | Ben. | Ben. |  |
| 8AA2 | Metering.MsSpdwr.SerNumEN | Anlagenkommunikation › Messwerte › Zähler an Speedwire | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Ben. | Ben. | Seriennummer des zugeordneten Energiezählers bzw. Home Managers |
| 8AA3 | Metering.MsSpdwr.UsSerNumEN | Anlagenkommunikation › Messwerte › Zähler an Speedwire | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Ben. | Ben. |  |
| 8AA4 | Wl.ExsNetw | Anlagenkommunikation › WLAN | Text |  |  |  |  | – | Ben. | Ben. |  |
| 8AA5 | Wl.DoAcq | Anlagenkommunikation › WLAN | Auswahl |  |  | 1146 |  | – | Ben. | Ben. |  |
| 8B1E |  |  | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | – | Ben. |  |
| 8B1F |  |  | U32 |  | 1 | 1 … 65535 |  | – | – | Ben. |  |
| 8B20 |  |  | Text |  |  |  |  | – | – | Ben. |  |
| 8B21 |  |  | Text |  |  |  |  | – | – | Ben. |  |
| 8B22 |  |  | Text |  |  |  |  | – | – | Ben. | SICHERHEIT: Proxy-Passwort, im Klartext mit Benutzer-Login lesbar |
| 8B2E | WebConn.SwRev | Externe Kommunikation › Webconnect | U32 |  | 1 | 0 … 4.29497e+09 |  | frei | Ben. | Ben. |  |
| 8B52 | WebConn.IsOn | Externe Kommunikation › Webconnect | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8B70 | Mb.TcpSrv.IsOn | Externe Kommunikation › Modbus › TCP-Server | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8B71 | Mb.TcpSrv.Port | Externe Kommunikation › Modbus › TCP-Server | U32 |  | 1 | 1 … 65535 |  | – | Ben. | Ben. |  |
| 8B72 | Mb.UdpSrv.IsOn | Externe Kommunikation › Modbus › UDP-Server | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Ben. | Ben. |  |
| 8B73 | Mb.UdpSrv.Port | Externe Kommunikation › Modbus › UDP-Server | U32 |  | 1 | 1 … 65535 |  | – | Ben. | Ben. |  |
| 8B74 | Mb.UntId | Externe Kommunikation › Modbus | U32 |  | 1 | 3 … 123 |  | – | Ben. | Ben. |  |
| 8C22 | Card.DatLogUsr | Datenaufzeichnung | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Ben. | Ben. |  |
| 8D21 |  |  | Text |  |  |  | 2 | frei | – | – |  |
| 8E7B |  |  | Auswahl |  |  | 1591, 2109, 3174, 3237, 3312, 4994, 5143 |  | frei | Ben. | Ben. |  |
| 9121 | Nameplate.CmpMain.SwRev | Gerätekomponenten › Typenschild › Hauptprozessor | U32 |  | 1 | PV: 0 … 4.29497e+09; SBS: 0 … 4.29497e+09; SHM: 4.29497e+09 … 4.29497e+09 |  | frei | Ben. | Ben. |  |
| 9225 | PCC.FlbInv.WMax | Anlagen- und Gerätesteuerung › Netzanschlusspunkt › Rückfallwerte für Wechselrichter | U32 | W | 1 | 0 … 5000 |  | – | Ben. | – |  |
| 9226 | PCC.FlbInv.WMaxNom | Anlagen- und Gerätesteuerung › Netzanschlusspunkt › Rückfallwerte für Wechselrichter | U32 | % | 0.01 | 0 … 100 |  | – | Ben. | – |  |
| 9233 | PCC.WMaxAsymMod | Anlagen- und Gerätesteuerung › Netzanschlusspunkt | Auswahl |  |  | 303 Aus, 308 Ein |  | – | – | Ben. | Schieflastbegrenzung, Modus |
| 9234 | PCC.WMaxAsym | Anlagen- und Gerätesteuerung › Netzanschlusspunkt | U32 | W | 1 | 0 … 500000 |  | – | – | Ben. | Schieflastbegrenzung in W |
| 92D6 | PCC.WMaxMod | Anlagen- und Gerätesteuerung › Netzanschlusspunkt | Auswahl |  |  | 303 Aus, 2137, 2138 |  | – | Ben. | Ben. | Abregelung: Einspeisebegrenzung am Netzanschlusspunkt, Modus |
| 92D7 | PCC.WMax | Anlagen- und Gerätesteuerung › Netzanschlusspunkt | U32 | W | 1 | 0 … 500000 |  | – | Ben. | Ben. | Abregelung: Einspeisebegrenzung am Netzanschlusspunkt in W |
| 92D8 | PCC.WMaxNom | Anlagen- und Gerätesteuerung › Netzanschlusspunkt | U32 | % | 1 | 0 … 100 |  | – | Ben. | Ben. | Abregelung: Einspeisebegrenzung am Netzanschlusspunkt in % |
| 931E | Plnt.VARtg | Netzanschluss › Anlage | U32 | VA | 1 | 1 … 4e+09 |  | – | Ben. | Ben. |  |
| 9522 |  |  | S32 |  | 1 | -500000 … 500000 | 16 | – | – | Ben. | unbekannte Tabelle (16 Einträge, ±500000), nicht im Export |
| 9523 |  |  | S32 |  | 1 | -500000 … 500000 | 16 | – | – | Ben. | unbekannte Tabelle (8 Einträge, ±500000), nicht im Export |
| 9526 |  |  | U32 |  | 1 | 0 … 127 | 16 | – | – | Inst. |  |
| 9527 |  |  | Auswahl |  |  | 803 inaktiv, 4207, 4208 | 16 | – | – | Inst. |  |
| 9528 |  |  | Text |  |  |  | 16 | – | – | Inst. |  |
| 954C |  |  | U32 |  | 1 | 9.46642e+08 … 9.7835e+08 | 16 | – | – | Ben. | unbekannte Zeittabelle (16 Einträge, Zeitstempel), nicht im Export |
| 954D |  |  | U32 |  | 1 | 9.46642e+08 … 9.7835e+08 | 16 | – | – | Ben. | unbekannte Zeittabelle (8 Einträge, Zeitstempel), nicht im Export |
| A21E | Nameplate.SerNum | Typenschild › Typenschild | U32 |  | 1 | PV: 0 … 4.29497e+09; SBS: 0 … 4.29497e+09; SHM: 0 … 4.29497e+09 |  | frei | Inst. | Ben. |  |
| A22F | Nameplate.MacId | Typenschild › Typenschild | Text |  |  |  |  | – | Inst. | Ben. |  |
| A230 | Nameplate.WlMacId | Typenschild › Typenschild | Text |  |  |  |  | – | Inst. | Ben. |  |
| A51E |  |  | Auswahl |  |  | 1146 |  | – | Ben. | – |  |
| A635 | Metering.TotkWhOutSet | AC-Seite › Messwerte | U32 | kWh | 1 | 0 … 4e+06 |  | – | Ben. | Ben. |  |
| A63A | Metering.GridMs.TotkWhOutOfs | AC-Seite › Messwerte › Netzmessungen Zähler | S32 | kWh | 1 | -4e+06 … 4e+06 |  | – | Ben. | Ben. |  |
| A63B | Metering.GridMs.TotkWhInOfs | AC-Seite › Messwerte › Netzmessungen Zähler | S32 | kWh | 1 | -4e+06 … 4e+06 |  | – | Ben. | Ben. |  |
| AA61 | Spdwr.Ip | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| AA62 | Spdwr.SnetMsk | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| AA63 | Spdwr.GwIp | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| AA64 | Spdwr.DnsSrvIp | Anlagenkommunikation › Speedwire | Text |  |  |  |  | – | Ben. | Ben. |  |
| AA8C |  |  | U32 |  |  | 0 … 4294967294 |  | frei | – | – |  |
| AA8D |  |  | U32 |  |  | 0 … 4294967294 |  | frei | – | – |  |

## 6802: Parameter, erweitert

Speedwire-Abfrage `0x5802`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 8222 |  |  | Auswahl |  |  | 603, 605, 651, 652, 655 |  | – | Inst. | Inst. |  |
| 822C | Nameplate.Bat.Vendor | Typenschild › Typenschild › Batterie | Auswahl |  |  | 461 SMA, 2340 LG Chem, 8605, 8620, 8631, 8632, 8633, 8637, 8645, 8648 | 6 | – | – | Inst. |  |
| 822D | Nameplate.Bat.ProdTm | Typenschild › Typenschild › Batterie | U32 |  | 1 | 0 … 4.29497e+09 | 3 | – | – | Inst. |  |
| 822E | Nameplate.Bat.Detl.Vendor | Typenschild › Typenschild › Batterie › Details | Text |  |  |  | 3 | – | – | Inst. |  |
| 822F | Nameplate.Bat.Detl.Typ | Typenschild › Typenschild › Batterie › Details | Text |  |  |  | 3 | – | – | Inst. |  |
| 8233 | Nameplate.ComRev | Typenschild › Typenschild | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 830F | Inverter.VRefIntMod | Gerät › Wechselrichter | Auswahl |  |  | 449, 1205 Netznennspannung |  | – | Inst. | – |  |
| 8317 | Sys.ComDiag | Gerät › System | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 8318 | Sys.EthDiag | Gerät › System | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 8327 | Inverter.FltAMod | Gerät › Wechselrichter | Auswahl |  |  | 303 Aus, 2121 |  | – | Inst. | – |  |
| 832B | Inverter.WMax | Gerät › Wechselrichter | U32 | W | 1 | PV: 0 … 5000; SBS: 0 … 3680 |  | – | Inst. | Inst. |  |
| 8333 | Inverter.StopTms | Gerät › Wechselrichter | U32 | s | 1 | 1 … 3600 |  | – | Inst. | Inst. |  |
| 8334 | Inverter.VRtg | Gerät › Wechselrichter | U32 | V | 1 | 0 … 1000 |  | – | Inst. | – |  |
| 8339 | Sys.SelfTstDmd | Gerät › System | Auswahl |  |  | 3585 Kein Selbsttest gesetzt, 7517 |  | – | Inst. | Inst. |  |
| 833A | Sys.SelfTst | Gerät › System | Auswahl |  |  | 1146 |  | – | Inst. | Inst. |  |
| 8348 | Coolsys.FanTst | Gerät › Kühlsystem | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | – |  |
| 834D | Operation.ValRsIstl | Gerät › Betrieb | Auswahl |  |  | 237, 353, 355, 356, 409, 411, 418, 568, 720 | 2 | – | Inst. | Inst. |  |
| 8373 | Operation.LodFnc | Gerät › Betrieb | Auswahl |  |  | 72 |  | – | Inst. | Inst. |  |
| 8388 | Sys.DevRstr | Gerät › System | Auswahl |  |  | 1146 |  | – | Inst. | Inst. |  |
| 839B | SwCmp.CmpMainBlt.SwRev | Gerät › Softwarekomponente › HP-Bootloader | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 839E | SwCmp.CmpWebUsrItf.SwRev | Gerät › Softwarekomponente › Version des WebUI | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 839F | SwCmp.CmpTmZn.SwRev | Gerät › Softwarekomponente › Zeitzonendatenbank | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 841F | Acs.PwdIstl | Benutzerrechte › Zugangskontrolle | Text |  |  |  |  | – | Inst. | Inst. | Passwort Installateur, nicht auslesen |
| 855D | DcCfg.MPPShdw.CycTms | DC-Seite › DC Einstellungen › SMA ShadeFix | U32 | min | 1 | 360 … 1800 |  | – | Inst. | – |  |
| 861E | Inverter.OutPhs | AC-Seite › Wechselrichter | Auswahl |  |  | 325, 327 Phase L2, 329, 402, 403, 404 |  | – | – | Inst. |  |
| 8638 | Eps.Vset | AC-Seite › Notstrombetrieb | U32 | V | 1 | 120 … 240 |  | – | – | Inst. |  |
| 8639 | Bck.Vset | AC-Seite › Backup | U32 | V | 1 | 120 … 240 |  | – | – | Inst. |  |
| 863A | Bck.VolCtl.hhLim | AC-Seite › Backup › Spannungsüberwachung | U32 | V | 1 | 120 … 300 |  | – | – | Inst. |  |
| 863B | Bck.VolCtl.hhLimTmms | AC-Seite › Backup › Spannungsüberwachung | U32 | ms | 0.1 | 0.1 … 5 |  | – | – | Inst. |  |
| 863C | Bck.VolCtl.hLim | AC-Seite › Backup › Spannungsüberwachung | U32 | V | 1 | 120 … 288 |  | – | – | Inst. |  |
| 863D | Bck.VolCtl.hLimTmms | AC-Seite › Backup › Spannungsüberwachung | U32 | ms | 1 | 100 … 60000 |  | – | – | Inst. |  |
| 863E | Bck.VMinBckStrt | AC-Seite › Backup | U32 | V | 1 | 100 … 230 |  | – | – | Inst. |  |
| 863F | Bck.BckModLodDeAct | AC-Seite › Backup | Auswahl |  |  | 4822, 4823, 4824 Dynamisch mit automatischer Abschaltung |  | – | – | Inst. |  |
| 8642 | Bck.BckBoxOpMod | AC-Seite › Backup | Auswahl |  |  | 303 Aus, 1438 Automatik, 1527 |  | – | – | Inst. |  |
| 8643 | Bck.RdtSw | AC-Seite › Backup | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | – | Inst. |  |
| 8644 | Bck.PhsCpl | AC-Seite › Backup | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | – | Inst. |  |
| 8645 | Bck.NGnd | AC-Seite › Backup | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | – | Inst. |  |
| 8646 | Bck.HiChaSttDrtInv | AC-Seite › Backup | U32 | % | 1 | 0 … 95 |  | – | – | Inst. |  |
| 8647 | Bck.SwAcknTmms | AC-Seite › Backup | U32 | ms | 1 | 150 … 1000 |  | – | – | Inst. |  |
| 8648 | Bck.SwOnVMin | AC-Seite › Backup | U32 | V | 1 | 110 … 240 |  | – | – | Inst. |  |
| 8649 | Bck.SwOnVminTmms | AC-Seite › Backup | U32 | ms | 1 | 100 … 600000 |  | – | – | Inst. |  |
| 865F | Inverter.PlntCtl.VRef | AC-Seite › Wechselrichter › Anlagensteuerung | U32 | V | 1 | 80 … 500 |  | – | Inst. | Inst. |  |
| 8661 | Inverter.PFMinQ1 | AC-Seite › Wechselrichter | U32 |  | 0.0001 | 0.4 … 1 |  | – | Inst. | Inst. |  |
| 8662 | Inverter.PFMinQ2 | AC-Seite › Wechselrichter | U32 |  | 0.0001 | 0.4 … 1 |  | – | Inst. | Inst. |  |
| 8663 | Inverter.PFMinQ3 | AC-Seite › Wechselrichter | U32 |  | 0.0001 | 0.4 … 1 |  | – | Inst. | Inst. |  |
| 8664 | Inverter.PFMinQ4 | AC-Seite › Wechselrichter | U32 |  | 0.0001 | 0.4 … 1 |  | – | Inst. | Inst. |  |
| 8666 | Inverter.WMaxIn | AC-Seite › Wechselrichter | S32 | W | 1 | PV: -150 … -150; SBS: -3680 … 0 |  | – | Inst. | Inst. |  |
| 8669 | Inverter.VAMaxOut | AC-Seite › Wechselrichter | U32 | VA | 1 | PV: 0 … 5000; SBS: 0 … 3680 |  | – | Inst. | Inst. |  |
| 866D | Inverter.VAMaxIn | AC-Seite › Wechselrichter | U32 | VA | 1 | PV: 0 … 5000; SBS: 0 … 3680 |  | – | Inst. | Inst. |  |
| 866E | Inverter.VArMaxQ1 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: 0 … 3000; SBS: 0 … 2208 |  | – | Inst. | Inst. |  |
| 866F | Inverter.VArMaxQ2 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: 0 … 3000; SBS: 0 … 2208 |  | – | Inst. | Inst. |  |
| 8670 | Inverter.VArMaxQ3 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: -3000 … 0; SBS: -2208 … 0 |  | – | Inst. | Inst. |  |
| 8671 | Inverter.VArMaxQ4 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: -3000 … 0; SBS: -2208 … 0 |  | – | Inst. | Inst. |  |
| 8672 | Inverter.PlntCtl.AppVol | AC-Seite › Wechselrichter › Anlagensteuerung | Auswahl |  |  | 4430 Außenleiterspannung, 4431 Strangspannung, 4432 Außenleiter- und Strangspannung |  | – | Inst. | Inst. |  |
| 8674 | Inverter.VArMaxZerWQ1 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: 0 … 3000; SBS: 0 … 2208 |  | – | Inst. | Inst. |  |
| 8675 | Inverter.VArMaxZerWQ2 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: 0 … 3000; SBS: 0 … 2208 |  | – | Inst. | Inst. |  |
| 8676 | Inverter.VArMaxZerWQ3 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: -3000 … 0; SBS: -2208 … 0 |  | – | Inst. | Inst. |  |
| 8677 | Inverter.VArMaxZerWQ4 | AC-Seite › Wechselrichter | S32 | var | 1 | PV: -3000 … 0; SBS: -2208 … 0 |  | – | Inst. | Inst. |  |
| 8678 | Inverter.PlntCtl.VRefMod | AC-Seite › Wechselrichter › Anlagensteuerung | Auswahl |  |  | 4430 Außenleiterspannung, 4431 Strangspannung |  | – | Inst. | Inst. |  |
| 86AE | Operation.BckBxCfgAnz | AC-Seite › Betrieb | U32 |  | 1 | 0 … 1 |  | – | – | Inst. |  |
| 871F | GridGuard.CntrySet | Netzüberwachung › Netzüberwachung | Auswahl |  |  | 306, 313, 333, 438, 1199, 7510, 7513, 7514, 7517, 7518, 7523, 7527, 7532, 7533, 7536, 7538, 7539, 7549, 7550, 7569, 7573, 7574, 7584 [DE] VDE-AR-N4105:2018 Erzeuger >4,6 kVA, 7585, 7586, 7587 [DE] VDE-AR-N4105:2018 Speicher ≤ 4,6kVA, 7590, 7592, 7594, 7595, 7599, 7600, 7602, 7603, 7606, 7607, 7610, 7612, 7615, 7625, 7633, 7636, 7658, 7661, 7662, 7663, 7664, 7688, 7693 | 6 | – | Inst. | Inst. |  |
| 8720 |  |  | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Inst. | Inst. |  |
| 8722 | GridGuard.CntryBas | Netzüberwachung › Netzüberwachung | Auswahl |  |  | 7584 [DE] VDE-AR-N4105:2018 Erzeuger >4,6 kVA, 7585, 7586, 7587 [DE] VDE-AR-N4105:2018 Speicher ≤ 4,6kVA, 7590, 7592, 7594, 7595, 7599, 7600, 7602, 7603, 7606, 7607, 7610, 7612, 7615, 7625, 7633, 7636, 7658, 7661, 7662, 7663, 7664, 7688, 7693 | 3 | – | Inst. | Inst. |  |
| 8727 |  |  | S32 |  | 0.001 | 0 … 0.1 |  | – | Inst. | Inst. |  |
| 8728 |  |  | S32 |  | 0.001 | -0.5 … 0.5 |  | – | Inst. | Inst. |  |
| 8729 |  |  | Auswahl |  |  | 43, 4546, 4547, 4548 |  | – | Inst. | Inst. |  |
| 872A | GridGuard.Cntry.LeakRisMin | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | kOhm | 1 | 30000 … 3e+06 |  | – | Inst. | Inst. |  |
| 872B | GridGuard.Cntry.PEOpnMon | Netzüberwachung › Netzüberwachung › Länderdatensatz | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 872E |  |  | S32 |  | 1 | -100 … 2000 |  | – | Inst. | Inst. |  |
| 872F |  |  | S32 |  | 0.001 | 0 … 0.1 |  | – | Inst. | Inst. |  |
| 8730 |  |  | S32 |  | 1 | -100 … 2000 |  | – | Inst. | Inst. |  |
| 8731 |  |  | S32 |  | 0.001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 8732 |  |  | S32 |  | 1 | 0 … 2000 |  | – | Inst. | Inst. |  |
| 8734 | GridGuard.Cntry.VolCtl.MaxPeakTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 0.001 | 0.1 … 5 |  | – | Inst. | Inst. |  |
| 8735 | GridGuard.Cntry.GriFltTms | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | s | 0.001 | 0 … 400 |  | – | Inst. | Inst. |  |
| 8736 | GridGuard.Cntry.GriFltReConTms | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | min | 0.001 | 0 … 6000 |  | – | Inst. | Inst. |  |
| 8737 | GridGuard.Cntry.GriFltMonTms | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | min | 0.001 | 0 … 6000 |  | – | Inst. | Inst. |  |
| 8738 | GridGuard.Cntry.GriStrTms | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | min | 0.001 | 0 … 1600 |  | – | Inst. | Inst. |  |
| 8739 | GridGuard.Cntry.AMaxOfsMod | Netzüberwachung › Netzüberwachung › Länderdatensatz | Auswahl |  |  | 4509 Auslöseschwelle Gleichstromüberwachung in A, 4510, 5442 |  | – | Inst. | Inst. |  |
| 873A | GridGuard.Cntry.AMaxOfsNom | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | % | 0.001 | 0 … 100 |  | – | Inst. | Inst. |  |
| 873B | GridGuard.Cntry.VolCtl.MaxPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1 … 2 |  | – | Inst. | Inst. |  |
| 873C | GridGuard.Cntry.VolCtl.hhLimPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1 … 2 |  | – | Inst. | Inst. |  |
| 873D | GridGuard.Cntry.VolCtl.hLimPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1 … 2 |  | – | Inst. | Inst. |  |
| 873E | GridGuard.Cntry.VolCtl.lLimPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 873F | GridGuard.Cntry.VolCtl.llLimPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 8740 | GridGuard.Cntry.VolCtl.MinPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 8741 | GridGuard.Cntry.VolCtl.MaxPuTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8742 | GridGuard.Cntry.VolCtl.RproPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1 … 2 |  | – | Inst. | Inst. |  |
| 8743 | GridGuard.Cntry.VolCtl.ReconMaxPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1 … 2 |  | – | Inst. | Inst. |  |
| 8744 | GridGuard.Cntry.VolCtl.ReconMinPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 8745 | GridGuard.Cntry.VolCtl.MaxPeakPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1.5 … 3 |  | – | Inst. | Inst. |  |
| 8746 | GridGuard.Cntry.FrqCtl.ReconMaxFrqMax | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 50 … 66 |  | – | Inst. | Inst. |  |
| 8747 | GridGuard.Cntry.FrqCtl.ConnMax | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 50 … 66 |  | – | Inst. | Inst. |  |
| 8748 | GridGuard.Cntry.FrqCtl.ConnMin | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 44 … 60 |  | – | Inst. | Inst. |  |
| 8749 | GridGuard.Cntry.VolCtl.ConnMaxPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 1 … 2 |  | – | Inst. | Inst. |  |
| 874A | GridGuard.Cntry.VolCtl.ConnMinPu | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | p.u. | 0.001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 8751 | GridGuard.Cntry.VolCtl.hhLimTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8753 | GridGuard.Cntry.VolCtl.hLimTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8755 | GridGuard.Cntry.VolCtl.lLimTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8757 | GridGuard.Cntry.VolCtl.llLimTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8759 | GridGuard.Cntry.VolCtl.MinTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8775 | GridGuard.Cntry.VolCtl.RproTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Spannungsüberwachung | U32 | ms | 1 | 40 … 10000 |  | – | Inst. | Inst. |  |
| 877F | GridGuard.Cntry.HzRtg | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | Hz | 0.01 | 44 … 65 |  | – | Inst. | Inst. |  |
| 8780 | GridGuard.Cntry.FrqCtl.Max | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 50 … 66 |  | – | Inst. | Inst. |  |
| 8781 | GridGuard.Cntry.FrqCtl.MaxTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8784 | GridGuard.Cntry.FrqCtl.hLim | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 50 … 66 |  | – | Inst. | Inst. |  |
| 8785 | GridGuard.Cntry.FrqCtl.hLimTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 8786 | GridGuard.Cntry.FrqCtl.lLim | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 44 … 60 |  | – | Inst. | Inst. |  |
| 8787 | GridGuard.Cntry.FrqCtl.lLimTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 878A | GridGuard.Cntry.FrqCtl.Min | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 44 … 60 |  | – | Inst. | Inst. |  |
| 878B | GridGuard.Cntry.FrqCtl.MinTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 0 … 1e+06 |  | – | Inst. | Inst. |  |
| 878C | GridGuard.Cntry.FrqCtl.ChgMax | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz/s | 0.01 | 0 … 10 |  | – | Inst. | Inst. |  |
| 878D | GridGuard.Cntry.FrqCtl.ChgMaxTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 0 … 10000 |  | – | Inst. | Inst. |  |
| 878E | GridGuard.Cntry.FrqCtl.ReconMin | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 44 … 60 |  | – | Inst. | Inst. |  |
| 878F | GridGuard.Cntry.FrqCtl.ReconMax | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 50 … 66 |  | – | Inst. | Inst. |  |
| 8790 | GridGuard.Cntry.FrqCtl.SwMax | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 50 … 66 |  | – | Inst. | Inst. |  |
| 8791 | GridGuard.Cntry.FrqCtl.SwMaxTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 40 … 1e+06 |  | – | Inst. | Inst. |  |
| 8792 | GridGuard.Cntry.FrqCtl.SwMin | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | Hz | 0.01 | 44 … 60 |  | – | Inst. | Inst. |  |
| 8793 | GridGuard.Cntry.FrqCtl.SwMinTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Frequenzüberwachung | U32 | ms | 1 | 40 … 1e+06 |  | – | Inst. | Inst. |  |
| 8794 | GridGuard.Cntry.AMaxOfs | Netzüberwachung › Netzüberwachung › Länderdatensatz | S32 | A | 0.001 | 0.02 … 2 |  | – | Inst. | Inst. |  |
| 8795 | GridGuard.Cntry.AMaxOfsTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz | U32 | ms | 1 | 0 … 10000 |  | – | Inst. | Inst. |  |
| 8799 | GridGuard.Cntry.Aid.HzMon.Stt | Netzüberwachung › Netzüberwachung › Länderdatensatz › Inselnetzerkennung › Frequenzüberwachung | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 879A | GridGuard.Cntry.Aid.HzMon.HzMonTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Inselnetzerkennung › Frequenzüberwachung | U32 | ms | 1 | 0 … 10000 |  | – | Inst. | Inst. |  |
| 879B | GridGuard.Cntry.Aid.AsymDet.Stt | Netzüberwachung › Netzüberwachung › Länderdatensatz › Inselnetzerkennung › Unsymmetrieerkennung | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | – |  |
| 879C | GridGuard.Cntry.Aid.AsymDet.AsymMax | Netzüberwachung › Netzüberwachung › Länderdatensatz › Inselnetzerkennung › Unsymmetrieerkennung | U32 | % | 1 | 0 … 50 |  | – | Inst. | – |  |
| 879D | GridGuard.Cntry.Aid.AsymDet.AsymMaxTmms | Netzüberwachung › Netzüberwachung › Länderdatensatz › Inselnetzerkennung › Unsymmetrieerkennung | U32 | ms | 1 | 0 … 10000 |  | – | Inst. | – |  |
| 8932 | Operation.CanTstMod | Batterie › Betrieb | U32 |  | 1 | 0 … 255 |  | – | – | Inst. |  |
| 8933 | Operation.RstBatCfg | Batterie › Betrieb | Auswahl |  |  | 1146 |  | – | – | Inst. |  |
| 8934 | BatUsDm.PPO.TOURng | Batterie › Nutzungsbereiche › Leistungsprofil | U32 | % | 0.01 | 0 … 100 |  | – | – | Inst. |  |
| 8935 | BatUsDm.PPO.PLSRng | Batterie › Nutzungsbereiche › Leistungsprofil | U32 | % | 0.01 | 0 … 100 |  | – | – | Inst. |  |
| 8936 | Bat.IstlMod | Batterie › Batterie | Auswahl |  |  | 303 Aus, 2289, 2290 |  | – | – | Inst. |  |
| 8949 | Operation.BatCfgAnz | Batterie › Betrieb | U32 |  | 1 | 1 … 3 |  | – | – | Inst. |  |
| 894F | BatUsDm.DschProDmLim | Batterie › Nutzungsbereiche | U32 | % | 1 | 0 … 5 | 3 | – | – | Inst. |  |
| 8950 | BatUsDm.DschProDmMin | Batterie › Nutzungsbereiche | U32 | % | 1 | 1 … 5 | 3 | – | – | Inst. |  |
| 8951 | BatUsDm.BckDmMin | Batterie › Nutzungsbereiche | U32 | % | 1 | 0 … 100 |  | – | – | Inst. |  |
| 8952 | BatUsDm.SelfCsmpBrd | Batterie › Nutzungsbereiche | U32 | % | 1 | 1 … 10 | 3 | – | – | Inst. |  |
| 8956 | BatUsDm.WCtlComCfg.BatChaSttMin | Batterie › Nutzungsbereiche › Externe Vorgabe | U32 | % | 1 | 0 … 100 |  | – | – | Inst. | Batteriesteuerung: minimaler SoC bei externer Vorgabe |
| 8957 | BatUsDm.WCtlComCfg.BatChaSttMax | Batterie › Nutzungsbereiche › Externe Vorgabe | U32 | % | 1 | 0 … 100 |  | – | – | Inst. | Batteriesteuerung: maximaler SoC bei externer Vorgabe |
| 8970 | BatConv.WMaxCha | Batterie › Batteriesteller | U32 | W | 1 | 0 … 6050 |  | – | – | Inst. | maximale Ladeleistung des Batteriewandlers |
| 8971 | BatConv.WMinCha | Batterie › Batteriesteller | U32 | W | 1 | 0 … 6000 |  | – | – | Inst. |  |
| 8972 | BatConv.WMaxDsch | Batterie › Batteriesteller | U32 | W | 1 | 0 … 6360 |  | – | – | Inst. | maximale Entladeleistung des Batteriewandlers |
| 8973 | BatConv.WMinDsch | Batterie › Batteriesteller | U32 | W | 1 | 0 … 6000 |  | – | – | Inst. |  |
| 8A00 | Nsd.EnWSptSubDev | Anlagenkommunikation › Netzsystemdienstleistungen | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | – | Inst. |  |
| 8A23 | Nsd.ExsDev | Anlagenkommunikation › Netzsystemdienstleistungen | Text |  |  |  | 12 | – | – | Inst. |  |
| 8A2B | RS485.ConnSpd | Anlagenkommunikation › RS485 | Auswahl |  |  | 3665 1200 bit/s, 3666 |  | – | Inst. | – |  |
| 8A2E | RS485.RS485Mod | Anlagenkommunikation › RS485 | Auswahl |  |  | 302, 4232, 4233 |  | – | Inst. | – |  |
| 8A2F | CmpMdul.RS485Mod | Anlagenkommunikation › Modulsteckplatz 1 | Auswahl |  |  | 302, 4231, 4232 |  | – | – | Inst. |  |
| 8A30 | CmpMdul2.RS485Mod | Anlagenkommunikation › Modulsteckplatz 2 | Auswahl |  |  | 302, 4231, 4232, 4233 |  | – | – | Inst. |  |
| 8A31 | RS485.Term | Anlagenkommunikation › RS485 | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | – |  |
| 8A75 | Spdwr.IgmpQryTx | Anlagenkommunikation › Speedwire | Auswahl |  |  | 303 Aus, 4478, 4479 Version 3 |  | – | Inst. | Inst. |  |
| 8A76 | Spdwr.IgmpQryTms | Anlagenkommunikation › Speedwire | U32 | min | 1 | 11 … 31744 |  | – | Inst. | Inst. |  |
| 8B43 | Mb.SunSpec.MdbPrflRev | Externe Kommunikation › Modbus › SunSpec | Auswahl |  |  | 5181, 5182 Standard (empfohlen) |  | – | Inst. | Inst. |  |
| 8B45 |  |  | U32 |  | 1 | 0 … 4 |  | – | Inst. | Inst. |  |
| 8B46 |  |  | U32 |  | 1 | 0 … 4 |  | – | Inst. | Inst. |  |
| 8B47 |  |  | U32 |  | 1 | 0 … 4 |  | – | Inst. | Inst. |  |
| 8B75 | Mb.ScdInEna | Externe Kommunikation › Modbus | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 8B8A | IecCfg.GoCfg.GoAppId | Externe Kommunikation › IEC 61850-Konfiguration › GOOSE-Konfiguration | U32 |  | 1 | 0 … 16384 |  | – | Inst. | Inst. |  |
| 8B8B | IecCfg.GoCfg.GoMacId | Externe Kommunikation › IEC 61850-Konfiguration › GOOSE-Konfiguration | Text |  |  |  |  | – | Inst. | Inst. |  |
| 9122 | Nameplate.CmpMain.HwRev | Gerätekomponenten › Typenschild › Hauptprozessor | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 9123 | Nameplate.CmpMain.Rev | Gerätekomponenten › Typenschild › Hauptprozessor | U32 |  | 1 | 0 … 255 |  | – | Inst. | Inst. |  |
| 9126 | Nameplate.CmpMain.HwVer | Gerätekomponenten › Typenschild › Hauptprozessor | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | – |  |
| 9129 | Nameplate.CmpCom.SwRev | Gerätekomponenten › Typenschild › Kommunikationsbaugruppe | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 912A | Nameplate.CmpCom.HwRev | Gerätekomponenten › Typenschild › Kommunikationsbaugruppe | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 9161 | Nameplate.CmpOS.SwRev | Gerätekomponenten › Typenschild › Betriebssystem | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| 9179 | Nameplate.CmpMdul.SwRev | Gerätekomponenten › Typenschild › Modulsteckplatz 1 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 917A | Nameplate.CmpMdul.HwRev | Gerätekomponenten › Typenschild › Modulsteckplatz 1 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 917D | Nameplate.CmpMdul.Typ | Gerätekomponenten › Typenschild › Modulsteckplatz 1 | Auswahl |  |  | 302, 920, 922, 923, 9378 |  | – | – | Inst. |  |
| 9181 | Nameplate.CmpMdul2.SwRev | Gerätekomponenten › Typenschild › Modulsteckplatz 2 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 9182 | Nameplate.CmpMdul2.HwRev | Gerätekomponenten › Typenschild › Modulsteckplatz 2 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 9185 | Nameplate.CmpMdul2.Typ | Gerätekomponenten › Typenschild › Modulsteckplatz 2 | Auswahl |  |  | 302, 924 RS485-Schnittstelle |  | – | – | Inst. |  |
| 9189 | Nameplate.CmpBMS.SwRev | Gerätekomponenten › Typenschild › Batteriemanagementsystem | U32 |  | 1 | 0 … 4.29497e+09 | 3 | – | – | Inst. |  |
| 918D | Nameplate.CmpBMS.Typ | Gerätekomponenten › Typenschild › Batteriemanagementsystem | Auswahl |  |  | 8607, 8610, 8619, 8621, 8623, 8628, 8629, 8630, 8634, 8636, 8638, 8642, 8643, 8644, 8647, 8649, 19045, 19046, 19073 | 9 | – | – | Inst. |  |
| 918F | Nameplate.CmpBMS.HwRevStr | Gerätekomponenten › Typenschild › Batteriemanagementsystem | Text |  |  |  | 3 | – | – | Inst. |  |
| 9190 |  |  | Text |  |  |  | 3 | – | – | Inst. |  |
| 919F | Nameplate.CmpBUC.SwRev | Gerätekomponenten › Typenschild › Backup-Controller | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A0 | Nameplate.CmpBUC.HwVer | Gerätekomponenten › Typenschild › Backup-Controller | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A1 | Nameplate.CmpBUC.Rev | Gerätekomponenten › Typenschild › Backup-Controller | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A2 | Nameplate.CmpBUC.SerNum | Gerätekomponenten › Typenschild › Backup-Controller | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A3 | Nameplate.CmpBUC.SusyId | Gerätekomponenten › Typenschild › Backup-Controller | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A4 | Nameplate.CmpBIM.SwRev | Gerätekomponenten › Typenschild › Batteriekommunikationsmodul | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A5 | Nameplate.CmpBIM.HwVer | Gerätekomponenten › Typenschild › Batteriekommunikationsmodul | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A6 | Nameplate.CmpBIM.Rev | Gerätekomponenten › Typenschild › Batteriekommunikationsmodul | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A7 | Nameplate.CmpBIM.SerNum | Gerätekomponenten › Typenschild › Batteriekommunikationsmodul | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 91A8 | Nameplate.CmpBIM.SusyId | Gerätekomponenten › Typenschild › Batteriekommunikationsmodul | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| 921C | Inverter.WModCfg.WCtlComCfg.TmsOut | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe | U32 | min | 1 | 0 … 3600 |  | – | – | Inst. | Batteriesteuerung: Timeout der Wirkleistungsvorgabe per Kommunikation |
| 921D | Inverter.WModCfg.WCtlComCfg.FlbWSpt | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe | S32 | W | 1 | -500000 … 500000 |  | – | – | Inst. | Batteriesteuerung: Rückfall-Sollwert nach Timeout |
| 9220 | Inverter.WGraRecon | Anlagen- und Gerätesteuerung › Wechselrichter | U32 | %/min | 1 | 1 … 10000 |  | – | Inst. | Inst. |  |
| 9221 | Inverter.WGraReconEna | Anlagen- und Gerätesteuerung › Wechselrichter | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9223 | Inverter.WGraConn | Anlagen- und Gerätesteuerung › Wechselrichter | U32 | %/min | 1 | 1 … 10000 |  | – | Inst. | Inst. |  |
| 9224 | Inverter.WGraMpp | Anlagen- und Gerätesteuerung › Wechselrichter | U32 | %/min | 1 | 1 … 10000 |  | – | Inst. | Inst. |  |
| 922A | Inverter.VArModCfg.VArCnstCfg.VAr | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle Blindleistungsvorgabe bei Wirkleistungsabgabe | S32 | var | 1 | PV: -3000 … 3000; SBS: -2208 … 2208 |  | – | Inst. | Inst. |  |
| 922B | Inverter.VArModCfg.VArCnstCfg.VArNom | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle Blindleistungsvorgabe bei Wirkleistungsabgabe | S32 | % | 0.1 | -100 … 100 |  | – | Inst. | Inst. |  |
| 922D | Inverter.VArModCfg.VArCnstCfgDmd.VAr | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle Blindleistungsvorgabe bei Nullwirkleistung | S32 | var | 1 | PV: -3000 … 3000; SBS: -2208 … 2208 |  | – | Inst. | Inst. |  |
| 922E | Inverter.VArModCfg.VArCnstCfgDmd.VArNom | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle Blindleistungsvorgabe bei Nullwirkleistung | S32 | % | 0.1 | -100 … 100 |  | – | Inst. | Inst. |  |
| 923B | Inverter.DGSModCfg.VArDynEna | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9240 | Inverter.WModCfg.GriSwOpnZerW | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Inst. | Inst. |  |
| 9241 | Inverter.WModCfg.WMod | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren | Auswahl |  |  | 303 Aus, 1077, 1078, 1079 Externe Wirkleistungsvorgabe |  | – | Inst. | Inst. | Batteriesteuerung: Betriebsart Wirkleistung, Externe Wirkleistungsvorgabe = Steuerung durch Energiemanager |
| 9242 | Inverter.WModCfg.WCnstCfg.W | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Manuelle Vorgabe | U32 | W | 1 | PV: 0 … 5000; SBS: 0 … 3680 |  | – | Inst. | Inst. |  |
| 9243 | Inverter.WModCfg.WCnstCfg.WNom | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Manuelle Vorgabe | U32 | % | 1 | 0 … 100 |  | – | Inst. | Inst. |  |
| 925E | Inverter.WCtlHzModCfg.WCtlHzCfg.HzStopWGra | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | U32 | %/min | 1 | 1 … 10000 |  | – | Inst. | Inst. |  |
| 925F | Inverter.WCtlHzModCfg.WCtlHzCfg.HzStopWGraTms | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | U32 | s | 1 | 0 … 1600 |  | – | Inst. | Inst. |  |
| 9262 | Inverter.WCtlHzModCfg.WCtlHzCfg.WCtlTmms | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | U32 | ms | 1 | 0 … 60000 |  | – | Inst. | Inst. |  |
| 9269 | Inverter.VArModCfg.ImpCpn.IsOn | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Impedanzkompensation | Auswahl |  |  | 1129 Ja, 1130 Nein |  | – | Inst. | Inst. |  |
| 926A | Inverter.VArModCfg.ImpCpn.OhmRis | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Impedanzkompensation | U32 | mOhm | 0.0001 | 0 … 10 |  | – | Inst. | Inst. |  |
| 926B | Inverter.VArModCfg.ImpCpn.InducRis | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Impedanzkompensation | U32 | mOhm | 0.0001 | 0 … 10 |  | – | Inst. | Inst. |  |
| 926C | Inverter.VArModCfg.ImpCpn.CapacRis | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Impedanzkompensation | U32 | MOhm | 0.01 | 0 … 4e+07 |  | – | Inst. | Inst. |  |
| 927F | Inverter.DGSModCfg.DGSMod | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | Auswahl |  |  | 303 Aus, 1265 Eingeschränkte dynamische Netzstützung |  | – | Inst. | Inst. |  |
| 92E5 | Inverter.CtlComCfg.CtlMsSrc | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten | Auswahl |  |  | 3053, 3547 Wechselrichter |  | – | – | Inst. | Messquelle für Regelung per Kommunikation |
| 92E6 | Inverter.CtlComCfg.WCtlCom.CtlComMssMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | Auswahl |  |  | 2506 Werte beibehalten, 2507 Rückfallwerte übernehmen |  | – | Inst. | Inst. | Batteriesteuerung: Verhalten bei Ausfall der Vorgabe (Grenzen per Kommunikation, Kanal 1) |
| 92E7 | Inverter.CtlComCfg.WCtlCom.TmsOut | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | U32 | min | 1 | 1 … 1800 |  | – | Inst. | Inst. | Batteriesteuerung: Timeout Grenzen per Kommunikation, Kanal 1 |
| 92E9 | Inverter.CtlComCfg.VArCtlCom.CtlComMssMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Q, externe Vorgabe | Auswahl |  |  | 2506 Werte beibehalten, 2507 Rückfallwerte übernehmen |  | – | Inst. | Inst. |  |
| 92EA | Inverter.CtlComCfg.VArCtlCom.TmsOut | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Q, externe Vorgabe | U32 | min | 1 | 1 … 1800 |  | – | Inst. | Inst. |  |
| 92EB | Inverter.CtlComCfg.VArCtlCom.FlbVArNom | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Q, externe Vorgabe | S32 | % | 0.01 | -100 … 100 |  | – | Inst. | Inst. |  |
| 92EC | Inverter.CtlComCfg.PFCtlCom.CtlComMssMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › cos φ, externe Vorgabe | Auswahl |  |  | 2506 Werte beibehalten, 2507 Rückfallwerte übernehmen |  | – | Inst. | Inst. |  |
| 92ED | Inverter.CtlComCfg.PFCtlCom.TmsOut | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › cos φ, externe Vorgabe | U32 | min | 1 | 1 … 1800 |  | – | Inst. | Inst. |  |
| 92EE | Inverter.CtlComCfg.PFCtlCom.FlbPF | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › cos φ, externe Vorgabe | S32 |  | 0.0001 | PV: 0.4 … 1; SBS: 0.8 … 1 |  | – | Inst. | Inst. |  |
| 92EF | Inverter.CtlComCfg.PFCtlCom.FlbPFExt | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › cos φ, externe Vorgabe | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt |  | – | Inst. | Inst. |  |
| 9501 | Inverter.VArModCfg.VArCtlWCfg.Trg.DsaVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 9502 | Inverter.VArModCfg.VArCtlWCfg.Trg.EnaVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 9503 | Inverter.VArModCfg.VArCtlWCfg.Dyn.ActTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Dynamik | U32 | s | 1 | 0 … 1000 |  | – | Inst. | Inst. |  |
| 9504 | Inverter.VArModCfg.PFCtlWCfg.Dyn.ActTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | U32 | s | 1 | 0 … 1000 |  | – | Inst. | Inst. |  |
| 9505 | Inverter.VArModCfg.VArCtlVolCfg.Dyn.VArTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | U32 | s | 1 | 1 … 1000 |  | – | – | Inst. |  |
| 9508 | Inverter.WCtlHzModCfg.RefModUn | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) | Auswahl |  |  | 4354 Maximale Wirkleistungsabgabe, 4443 Momentanleistung, 4444 |  | – | Inst. | Inst. |  |
| 950A | Inverter.WGraConnEna | Anlagen- und Gerätesteuerung › Wechselrichter | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9519 | Inverter.WGraMppEna | Anlagen- und Gerätesteuerung › Wechselrichter | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 951A | Inverter.VArModCfg.VArCtlWCfg.Trg.DsaUnVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 951B | Inverter.VArModCfg.VArCtlWCfg.Trg.EnaUnVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 951C | Inverter.VArModCfg.PFCtlWCfg.Trg.DsaUnVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 951D | Inverter.VArModCfg.PFCtlWCfg.Trg.EnaUnVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 9521 | PCC.PPO.FuncEna | Anlagen- und Gerätesteuerung › Netzanschlusspunkt › Leistungsprofil | Auswahl |  |  | 802, 803 inaktiv |  | – | – | Inst. |  |
| 952C | Inverter.VArModCfg.VArNomRefMod | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 4405 Maximale Wirkleistung WMax, 4406 |  | – | Inst. | Inst. |  |
| 952D | Inverter.WCtlHzModCfg.WCtlHzCfg.HystEnaOv | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 952E | Inverter.WCtlHzModCfg.WCtlHzCfg.HystEnaUn | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9530 | Inverter.VArModCfg.VArCtlVolCfg.Crv.XVal | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Kennlinie | U32 | p.u. | 0.001 | 0 … 2 | 8 | – | Inst. | Inst. |  |
| 9531 | Inverter.VArModCfg.VArCtlVolCfg.Crv.YVal | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Kennlinie | S32 | % | 0.001 | -100 … 100 | 8 | – | Inst. | Inst. |  |
| 9534 | Inverter.WModCfg.WCtlComCfg2.LoPrioEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe 2 | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9536 | Inverter.VArModCfg.VArCtlVolCfg.VolRef.AutnAdjMod | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Bezugsspannungsanpassung | Auswahl |  |  | 303 Aus, 308 Ein, 1438 Automatik |  | – | Inst. | Inst. |  |
| 9538 | Inverter.CtlComCfg.VArCtlVolCom.FlbVolRefPu | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Bezugsspannungsvorgabe | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 9539 | Inverter.WModCfg.WCtlComCfg.Dyn.WTms | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 953A | Inverter.WModCfg.WCtlComCfg.Dyn.WGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 953B | Inverter.WModCfg.WCtlComCfg.Dyn.WGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe › Dynamik | U32 | %/s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 953C | Inverter.WModCfg.WCtlComCfg.Dyn.WGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe › Dynamik | U32 | %/s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 953D | Inverter.VArModCfg.VArCtlVolCfg.Crv.NumPtMax | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Kennlinie | U32 |  | 1 | 8 … 8 |  | – | Inst. | Inst. |  |
| 953E | Inverter.VArModCfg.VArCtlVolCfg.VolRef.AutnAdjTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Bezugsspannungsanpassung | U32 | min | 1 | 1 … 100000 |  | – | Inst. | Inst. |  |
| 9541 | Inverter.VArModCfg.PFMinEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9542 | Inverter.VArModCfg.OutWNomLimAct | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | S32 | % | 0.001 | 0 … 100 |  | – | Inst. | Inst. |  |
| 9543 | Inverter.VArModCfg.OutWNomLimDeAct | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | S32 | % | 0.001 | 0 … 100 |  | – | Inst. | Inst. |  |
| 9544 | Inverter.VArModCfg.InWNomLimAct | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | S32 | % | 0.001 | 0 … 100 |  | – | Inst. | Inst. |  |
| 9545 | Inverter.VArModCfg.InWNomLimDeAct | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | S32 | % | 0.001 | 0 … 100 |  | – | Inst. | Inst. |  |
| 9552 | Inverter.WCtlHzModCfg.HzFilTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | – |  |
| 9553 | Inverter.WCtlHzModCfg.HzFilTms | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) | U32 | s | 0.01 | 0.01 … 5 |  | – | Inst. | – |  |
| 9565 | Inverter.CtlComCfg.PFCtlCom.FlbPFIn | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › cos φ, externe Vorgabe | U32 |  | 0.0001 | PV: 0.4 … 1; SBS: 0.8 … 1 |  | – | Inst. | Inst. |  |
| 9566 | Inverter.CtlComCfg.PFCtlCom.FlbPFExtIn | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › cos φ, externe Vorgabe | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt |  | – | Inst. | Inst. |  |
| 9567 | Inverter.VArModCfg.PFCnstCfg.PFOut | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle cos φ-Vorgabe | U32 |  | 0.0001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 9568 | Inverter.VArModCfg.PFCnstCfg.PFExtOut | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle cos φ-Vorgabe | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt |  | – | Inst. | Inst. |  |
| 9569 | Inverter.VArModCfg.PFCnstCfg.PFIn | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle cos φ-Vorgabe | U32 |  | 0.0001 | 0 … 1 |  | – | Inst. | Inst. |  |
| 956A | Inverter.VArModCfg.PFCnstCfg.PFExtIn | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle cos φ-Vorgabe | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt |  | – | Inst. | Inst. |  |
| 956B | Inverter.VArModCfg.PFCfg.Dyn.WFilTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 956C | Inverter.VArModCfg.PFCfg.Dyn.WFilTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 956D | Inverter.VArModCfg.PFCfg.Dyn.VArTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 956E | Inverter.VArModCfg.PFCfg.Dyn.VArTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 956F | Inverter.VArModCfg.PFCfg.Dyn.VArGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9570 | Inverter.VArModCfg.PFCfg.Dyn.VArGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 9571 | Inverter.VArModCfg.VArCfg.Crv.CrvEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Kennlinie | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9572 | Inverter.VArModCfg.VArCfg.Crv.XVal | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Kennlinie | U32 | p.u. | 0.01 | 0 … 2 | 4 | – | Inst. | Inst. |  |
| 9573 | Inverter.VArModCfg.VArCfg.Crv.YVal | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Kennlinie | S32 | % | 0.01 | -100 … 100 | 4 | – | Inst. | Inst. |  |
| 9574 | Inverter.VArModCfg.VArCnstCfgIn.VArNom | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle Blindleistungsvorgabe bei Wirkleistungsaufnahme | S32 | % | 0.1 | -100 … 100 |  | – | Inst. | Inst. |  |
| 9575 | Inverter.VArModCfg.VArCnstCfgIn.VAr | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Manuelle Blindleistungsvorgabe bei Wirkleistungsaufnahme | S32 | var | 1 | PV: -3000 … 3000; SBS: -2208 … 2208 |  | – | Inst. | Inst. |  |
| 9577 | Inverter.VArModCfg.VArCfg.Dyn.VArTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9578 | Inverter.VArModCfg.VArCfg.Dyn.VArTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 9579 | Inverter.VArModCfg.VArCfg.Dyn.VArGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 957A | Inverter.VArModCfg.VArCfg.Dyn.VArGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 957B | Inverter.VArLimVolCfg.Ena | Anlagen- und Gerätesteuerung › Wechselrichter › Spannungsabhängige Blindleistungsbegrenzung | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 957D | Inverter.VArModCfg.HystTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | U32 | s | 0.01 | 0 … 20 |  | – | Inst. | Inst. |  |
| 957E | Inverter.VArModCfg.VArModOut | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1070, 1071, 1072, 1073, 1074, 1075, 1076, 4562 | 2 | – | Inst. | Inst. |  |
| 957F | Inverter.VArModCfg.VArModIn | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1070, 1071, 1072, 1073, 1074, 1075, 1076, 2270, 4562 | 2 | – | Inst. | Inst. |  |
| 9580 | Inverter.VArModCfg.VArModZerW | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1070, 1071, 1072, 1073 |  | – | Inst. | Inst. |  |
| 9581 | Inverter.VArModCfg.VArModOutFlb | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1071, 1073, 1074, 1076, 4562, 4583 Verfahren beibehalten | 2 | – | Inst. | Inst. |  |
| 9582 | Inverter.VArModCfg.VArModInFlb | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1071, 1073, 1074, 1076, 4562, 4583 Verfahren beibehalten | 2 | – | Inst. | Inst. |  |
| 9583 | Inverter.VArModCfg.VArModZerWFlb | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 303 Aus, 1069, 1071, 1073, 4583 Verfahren beibehalten |  | – | Inst. | Inst. |  |
| 9586 | Inverter.VArModCfg.VArCfg.Dyn.VArGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu Blindleistungsvorgaben › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 9587 | Inverter.VArModCfg.PFCfg.Dyn.VArGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Erweiterte Einstellungen zu cos φ-Vorgaben › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 9589 | Inverter.DGSModCfg.AvLtTms | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | U32 | min | 1 | 5 … 300 |  | – | Inst. | Inst. |  |
| 958A | Inverter.DGSModCfg.VRefThMod | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | Auswahl |  |  | 1205 Netznennspannung, 4429 |  | – | Inst. | Inst. |  |
| 958C | Inverter.DGSModCfg.ZerCurOvVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | U32 | p.u. | 0.01 | 1 … 1.4 |  | – | Inst. | Inst. |  |
| 958D | Inverter.DGSModCfg.ZerCurUnVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | U32 | p.u. | 0.01 | 0 … 1 |  | – | Inst. | Inst. |  |
| 9591 | Inverter.WCtlHzModCfg.Ena | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9592 | Inverter.WCtlHzModCfg.RefModOv | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) | Auswahl |  |  | 4354 Maximale Wirkleistungsabgabe, 4443 Momentanleistung, 4444 |  | – | Inst. | Inst. |  |
| 9593 | Inverter.WCtlHzModCfg.WTms | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) | U32 | s | 0.01 | 0.01 … 60 |  | – | Inst. | Inst. |  |
| 9594 | Inverter.WCtlHzModCfg.WCtlHzCfg.HzOv | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | U32 | Hz | 0.001 | 50 … 66 | 3 | – | Inst. | Inst. |  |
| 9595 | Inverter.WCtlHzModCfg.WCtlHzCfg.HzOvGra | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | S32 | % | 0.001 | -200 … 0 | 3 | – | Inst. | Inst. |  |
| 9596 | Inverter.WCtlHzModCfg.WCtlHzCfg.HzUn | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | S32 | Hz | 0.001 | 44 … 60 | 3 | – | Inst. | Inst. |  |
| 9597 | Inverter.WCtlHzModCfg.WCtlHzCfg.HzUnGra | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | S32 | % | 0.001 | -200 … 0 | 3 | – | Inst. | Inst. |  |
| 95A5 | Inverter.VArModCfg.VArCtlVolCfg.Crv.NumPt | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Kennlinie | U32 |  | 1 | 0 … 8 |  | – | Inst. | Inst. |  |
| 95A6 | Inverter.WCtlHzModCfg.WCtlHzCfg.HzOvStop | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | S32 | Hz | 0.001 | 50 … 66 |  | – | Inst. | Inst. |  |
| 95A7 | Inverter.WCtlHzModCfg.WCtlHzCfg.HzUnStop | Anlagen- und Gerätesteuerung › Wechselrichter › Frequenzabhängige Wirkleistungsanpassung P(f) › P(f)-Kennlinie | S32 | Hz | 0.001 | 44 … 60 |  | – | Inst. | Inst. |  |
| 95A8 | Inverter.CtlComCfg.VArCtlVolCom.CtlComMssMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Bezugsspannungsvorgabe | Auswahl |  |  | 2506 Werte beibehalten, 2507 Rückfallwerte übernehmen |  | – | Inst. | Inst. |  |
| 95A9 | Inverter.DGSModCfg.HystVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Dynamische Netzstützung | U32 | p.u. | 0.01 | 0 … 1 |  | – | Inst. | Inst. |  |
| 95AA | Inverter.CtlComCfg.WCtlCom2.CtlComMssMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | Auswahl |  |  | 2506 Werte beibehalten, 2507 Rückfallwerte übernehmen |  | – | Inst. | Inst. | Batteriesteuerung: Verhalten bei Ausfall, Kanal 2 |
| 95AB | Inverter.CtlComCfg.WCtlCom.FlbWMin | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | S32 | W | 0.01 | -3680 … 0 |  | – | – | Inst. | Batteriesteuerung: Rückfall-Untergrenze (negativ = Laden), Kanal 1 |
| 95AC | Inverter.CtlComCfg.WCtlCom.FlbWMax | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | S32 | W | 0.01 | 0 … 3680 |  | – | – | Inst. | Batteriesteuerung: Rückfall-Obergrenze (positiv = Entladen), Kanal 1 |
| 95AD | Inverter.CtlComCfg.WCtlCom2.FlbWMin | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | S32 | W | 0.01 | -3680 … 0 |  | – | – | Inst. | Batteriesteuerung: Rückfall-Untergrenze, Kanal 2 |
| 95AE | Inverter.CtlComCfg.WCtlCom2.FlbWMax | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | S32 | W | 0.01 | 0 … 3680 |  | – | – | Inst. | Batteriesteuerung: Rückfall-Obergrenze, Kanal 2 |
| 95AF | Inverter.WModCfg.WCtlComCfg.Dyn.WTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95B0 | Inverter.CtlComCfg.WCtlCom2.TmsOut | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | U32 | min | 1 | 1 … 1800 |  | – | Inst. | Inst. | Batteriesteuerung: Timeout, Kanal 2 |
| 95B1 | Inverter.WModCfg.WCtlComCfg2.Dyn.WTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe 2 › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95B2 | Inverter.WModCfg.WCtlComCfg2.Dyn.WTms | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe 2 › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95B3 | Inverter.WModCfg.WCtlComCfg2.Dyn.WGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe 2 › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95B4 | Inverter.WModCfg.WCtlComCfg2.Dyn.WGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe 2 › Dynamik | U32 | %/s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95B5 | Inverter.WModCfg.WCtlComCfg2.Dyn.WGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Externe Vorgabe 2 › Dynamik | U32 | %/s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95C1 | Inverter.VArModCfg.VArCtlVolCfg.Dyn.VArTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95C2 | Inverter.VArModCfg.VArCtlVolCfg.Dyn.VArGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95C3 | Inverter.VArModCfg.VArCtlVolCfg.Dyn.VArGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95C4 | Inverter.VArModCfg.VArCtlVolCfg.Dyn.VArGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95C5 | Inverter.VArModCfg.VArCtlWCfg.Crv.NumPtMax | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Kennlinie | U32 |  | 1 | 8 … 8 |  | – | Inst. | Inst. |  |
| 95C6 | Inverter.VArModCfg.VArCtlWCfg.Crv.NumPt | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Kennlinie | U32 |  | 1 | 0 … 8 |  | – | Inst. | Inst. |  |
| 95C7 | Inverter.VArModCfg.VArCtlWCfg.Crv.XVal | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Kennlinie | S32 | % | 0.001 | -100 … 100 | 8 | – | Inst. | Inst. |  |
| 95C8 | Inverter.VArModCfg.VArCtlWCfg.Crv.YVal | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Kennlinie | S32 | % | 0.001 | -100 … 100 | 8 | – | Inst. | Inst. |  |
| 95C9 | Inverter.VArModCfg.VArCtlWCfg.Dyn.VArTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95CA | Inverter.VArModCfg.VArCtlWCfg.Dyn.VArTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95CB | Inverter.VArModCfg.VArCtlWCfg.Dyn.VArGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95CC | Inverter.VArModCfg.VArCtlWCfg.Dyn.VArGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95CD | Inverter.VArModCfg.VArCtlWCfg.Dyn.VArGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(P)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95CE | Inverter.VArModCfg.PFCtlWCfg.Trg.DsaVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 95CF | Inverter.VArModCfg.PFCtlWCfg.Trg.EnaVolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Trigger | U32 | p.u. | 0.01 | 0 … 2 |  | – | Inst. | Inst. |  |
| 95D0 | Inverter.VArModCfg.PFCtlWCfg.Crv.NumPtMax | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Kennlinie | U32 |  | 1 | 4 … 4 |  | – | Inst. | Inst. |  |
| 95D1 | Inverter.VArModCfg.PFCtlWCfg.Crv.NumPt | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Kennlinie | U32 |  | 1 | 0 … 4 |  | – | Inst. | Inst. |  |
| 95D2 | Inverter.VArModCfg.PFCtlWCfg.Crv.PFExt | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Kennlinie | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt | 4 | – | Inst. | Inst. |  |
| 95D3 | Inverter.VArModCfg.PFCtlWCfg.Crv.PF | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Kennlinie | U32 |  | 0.0001 | 0 … 1 | 4 | – | Inst. | Inst. |  |
| 95D4 | Inverter.VArModCfg.PFCtlWCfg.Crv.WNom | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Kennlinie | S32 | % | 1 | -100 … 100 | 4 | – | Inst. | Inst. |  |
| 95D5 | Inverter.VArModCfg.PFCtlWCfg.Dyn.WFilTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95D6 | Inverter.VArModCfg.PFCtlWCfg.Dyn.WFilTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95D7 | Inverter.VArModCfg.PFCtlWCfg.Dyn.VArTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95D8 | Inverter.VArModCfg.PFCtlWCfg.Dyn.VArTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95D9 | Inverter.VArModCfg.PFCtlWCfg.Dyn.VArGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95DA | Inverter.VArModCfg.PFCtlWCfg.Dyn.VArGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95DB | Inverter.VArModCfg.PFCtlWCfg.Dyn.VArGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(P)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95DD | Inverter.VArModCfg.VRefMod | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren | Auswahl |  |  | 4520 Mittelwert der Strangspannungen, 4521 |  | – | Inst. | Inst. |  |
| 95DE | Inverter.WModCfg.WCtlVolCfg.Ena | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95DF | Inverter.WModCfg.WCtlVolCfg.WTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95E0 | Inverter.WModCfg.WCtlVolCfg.WTms | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95E1 | Inverter.WModCfg.WCtlVolCfg.WGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95E2 | Inverter.WModCfg.WCtlVolCfg.WGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | U32 | %/s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95E3 | Inverter.WModCfg.WCtlVolCfg.WGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | U32 | %/s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95E4 | Inverter.WModCfg.WCtlVolCfg.ActTms | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | U32 | s | 1 | 0 … 1000 |  | – | Inst. | Inst. |  |
| 95E5 | Inverter.WModCfg.WCtlVolCfg.Crv.NumPtMax | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) › Kennlinie | U32 |  | 1 | 8 … 8 |  | – | Inst. | Inst. |  |
| 95E6 | Inverter.WModCfg.WCtlVolCfg.Crv.NumPt | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) › Kennlinie | U32 |  | 1 | 0 … 8 |  | – | Inst. | Inst. |  |
| 95E7 | Inverter.WModCfg.WCtlVolCfg.Crv.XVal | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) › Kennlinie | U32 | p.u. | 0.001 | 0 … 2 | 8 | – | Inst. | Inst. |  |
| 95E8 | Inverter.WModCfg.WCtlVolCfg.Crv.YVal | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) › Kennlinie | S32 | % | 0.001 | -100 … 100 | 8 | – | Inst. | Inst. |  |
| 95ED | Inverter.VArModCfg.PFCtlVolCfg.Crv.NumPtMax | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Kennlinie | U32 |  | 1 | 4 … 4 |  | – | Inst. | Inst. |  |
| 95EE | Inverter.VArModCfg.PFCtlVolCfg.Crv.NumPt | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Kennlinie | U32 |  | 1 | 0 … 4 |  | – | Inst. | Inst. |  |
| 95EF | Inverter.VArModCfg.PFCtlVolCfg.Crv.VolPu | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Kennlinie | U32 | p.u. | 0.001 | 0 … 2 | 4 | – | Inst. | Inst. |  |
| 95F0 | Inverter.VArModCfg.PFCtlVolCfg.Crv.PFExt | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Kennlinie | Auswahl |  |  | 1041 Übererregt, 1042 Untererregt | 4 | – | Inst. | Inst. |  |
| 95F1 | Inverter.VArModCfg.PFCtlVolCfg.Crv.PF | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Kennlinie | U32 |  | 0.01 | 0 … 1 | 4 | – | Inst. | Inst. |  |
| 95F2 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.WFilTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95F3 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.WFilTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95F4 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.VArTmEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95F5 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.VArTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | U32 | s | 0.01 | 0.01 … 1000 |  | – | Inst. | Inst. |  |
| 95F6 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.VArGraEna | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 95F7 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.VArGraPos | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95F8 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.VArGraNeg | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | U32 | %/s | 0.01 | 0.01 … 10000 |  | – | Inst. | Inst. |  |
| 95F9 | Inverter.VArModCfg.PFCtlVolCfg.Dyn.ActTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › cos φ(U)-Kennlinie › Dynamik | U32 | s | 1 | 0 … 1000 |  | – | Inst. | Inst. |  |
| 95FC | Inverter.WModCfg.WCtlVolCfg.VRefMod | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | Auswahl |  |  | 4520 Mittelwert der Strangspannungen, 4521 |  | – | Inst. | Inst. |  |
| 95FD | Inverter.WModCfg.WCtlVolCfg.WRefMod | Anlagen- und Gerätesteuerung › Wechselrichter › Wirkleistungsverfahren › Spannungsabhängige Wirkleistungsanpassung P(U) | Auswahl |  |  | 4405 Maximale Wirkleistung WMax, 4443 Momentanleistung, 4444 |  | – | Inst. | Inst. |  |
| 95FE | Inverter.VArModCfg.VArCtlVolCfg.Dyn.ActTms | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | U32 | s | 1 | 0 … 1000 |  | – | Inst. | Inst. |  |
| 95FF | Inverter.CtlComCfg.VArCtlVolCom.TmsOut | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Bezugsspannungsvorgabe | U32 | min | 1 | 1 … 1800 |  | – | Inst. | Inst. |  |
| 9603 | Inverter.VArGraConn | Anlagen- und Gerätesteuerung › Wechselrichter | U32 | %/min | 1 | 1 … 10000 |  | – | Inst. | Inst. |  |
| 9604 | Inverter.VArGraConnEna | Anlagen- und Gerätesteuerung › Wechselrichter | Auswahl |  |  | 303 Aus, 308 Ein |  | – | Inst. | Inst. |  |
| 9648 | Inverter.VArModCfg.VArCtlVolCfg.Dyn.VArTmsPrc | Anlagen- und Gerätesteuerung › Wechselrichter › Blindleistungsverfahren › Q(U)-Kennlinie › Dynamik | U32 | s | 0.01 | 1 … 1000 |  | – | Inst. | – |  |
| 9657 | Inverter.CtlComCfg.WCtlCom.WGraFlb | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | U32 | %/s | 0.001 | 0.01 … 1000 |  | – | Inst. | – |  |
| 9658 | Inverter.CtlComCfg.WCtlCom2.WGraFlb | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | U32 | %/s | 0.001 | 0.01 … 1000 |  | – | Inst. | – |  |
| 9659 | Inverter.CtlComCfg.WCtlCom.GraFlbMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | Auswahl |  |  | 303 Aus, 5314, 5315 |  | – | Inst. | – |  |
| 965A | Inverter.CtlComCfg.WCtlCom2.GraFlbMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | Auswahl |  |  | 303 Aus, 5314, 5315 |  | – | Inst. | – |  |
| 965B | Inverter.CtlComCfg.VArCtlCom.VArGraFlb | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Q, externe Vorgabe | U32 | %/s | 0.001 | 0.01 … 1000 |  | – | Inst. | – |  |
| 965D | Inverter.CtlComCfg.VArCtlCom.GraFlbMod | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Q, externe Vorgabe | Auswahl |  |  | 303 Aus, 5314, 5315 |  | – | Inst. | – |  |
| 9663 | Inverter.CtlComCfg.WCtlCom.FlbWMinNom | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | S32 | % | 0.01 | -100 … 100 |  | – | Inst. | – |  |
| 9664 | Inverter.CtlComCfg.WCtlCom.FlbWMaxNom | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe | S32 | % | 0.01 | -100 … 100 |  | – | Inst. | – |  |
| 9665 | Inverter.CtlComCfg.WCtlCom2.FlbWMinNom | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | S32 | % | 0.01 | -100 … 100 |  | – | Inst. | – |  |
| 9666 | Inverter.CtlComCfg.WCtlCom2.FlbWMaxNom | Anlagen- und Gerätesteuerung › Wechselrichter › Anlagensteuerung und Rückfallverhalten › Externe Wirkleistungsvorgabe 2 | S32 | % | 0.01 | -100 … 100 |  | – | Inst. | – |  |
| 990E | Sys.DevRs | Gerät › System | Auswahl |  |  | 1146 |  | – | Inst. | Inst. |  |
| A62A | Metering.TotOpTmhSet | AC-Seite › Messwerte | U32 | h | 1 | 0 … 440000 |  | – | Inst. | Inst. |  |
| A62B | Metering.TotFeedTmhSet | AC-Seite › Messwerte | U32 | h | 1 | 0 … 440000 |  | – | Inst. | Inst. |  |
| B11E | Nameplate.CmpBMS.MdulSerNumBatARck1 | Gerätekomponenten › Typenschild › Batteriemanagementsystem | Text |  |  |  | 8 | – | – | Inst. |  |
| B11F | Nameplate.CmpBMS.MdulSerNumBatBRck1 | Gerätekomponenten › Typenschild › Batteriemanagementsystem | Text |  |  |  | 8 | – | – | Inst. |  |
| B120 | Nameplate.CmpBMS.MdulSerNumBatCRck1 | Gerätekomponenten › Typenschild › Batteriemanagementsystem | Text |  |  |  | 8 | – | – | Inst. |  |
| B121 | Nameplate.CmpMain.SerNum | Gerätekomponenten › Typenschild › Hauptprozessor | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| B122 | Nameplate.CmpMain.SusyId | Gerätekomponenten › Typenschild › Hauptprozessor | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| B129 | Nameplate.CmpCom.SerNum | Gerätekomponenten › Typenschild › Kommunikationsbaugruppe | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| B12A | Nameplate.CmpCom.SusyId | Gerätekomponenten › Typenschild › Kommunikationsbaugruppe | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| B179 | Nameplate.CmpMdul.SerNum | Gerätekomponenten › Typenschild › Modulsteckplatz 1 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| B17A | Nameplate.CmpMdul.SusyId | Gerätekomponenten › Typenschild › Modulsteckplatz 1 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| B181 | Nameplate.CmpMdul2.SerNum | Gerätekomponenten › Typenschild › Modulsteckplatz 2 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| B182 | Nameplate.CmpMdul2.SusyId | Gerätekomponenten › Typenschild › Modulsteckplatz 2 | U32 |  | 1 | 0 … 4.29497e+09 |  | – | – | Inst. |  |
| B18A | Nameplate.CmpBMS.SusyId | Gerätekomponenten › Typenschild › Batteriemanagementsystem | U32 |  | 1 | 0 … 4.29497e+09 | 3 | – | – | Inst. |  |
| B18B | Nameplate.CmpBMS.SerNumTxt | Gerätekomponenten › Typenschild › Batteriemanagementsystem | Text |  |  |  | 3 | – | – | Inst. |  |
| B224 |  |  | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| B225 |  |  | U32 |  | 1 | 0 … 4.29497e+09 |  | – | Inst. | Inst. |  |
| B226 | PCC.EnMtrTmOut | Anlagen- und Gerätesteuerung › Netzanschlusspunkt | U32 | s | 0.1 | 1 … 1800 |  | – | Inst. | – |  |

## 6300: weitere Gruppe

Speedwire-Abfrage `0x5300`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 251E | DcMs.Watt |  |  |  | 1 |  |  | – | – | – |  |
| 451F | DcMs.Vol |  |  |  | 0.01 |  |  | – | – | – |  |
| 4521 | DcMs.Amp |  |  |  | 0.001 |  |  | – | – | – |  |

## 6322: weitere Gruppe

Speedwire-Abfrage `0x5322`.

| LRI | Name | Menü | Typ | Einheit | Faktor | Bereich | Anz. | SHM | PV | SBS | Bemerkung |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 851E | DcCfg.StrVol | DC-Seite › DC Einstellungen | 0x00 | V | ~0.01 |  | 2 | – | – | – | nur im Export |
| 851F | DcCfg.StrTms | DC-Seite › DC Einstellungen | 0x00 | s |  |  | 2 | – | – | – | nur im Export |
| 854D | DcCfg.ConstVolCtl.Vset | DC-Seite › DC Einstellungen › Konstantspannungssteuerung | 0x00 | V | ~0.01 |  | 2 | – | – | – | nur im Export |

## Einheitencodes

Wort 4 der Beschreibungsdatensätze (`x01`/`x03`-Abfragen), zugeordnet über die Einheit im Export. Die Weboberfläche rechnet manche Einheiten um (s in min, Ohm in kOhm/MOhm), deshalb stehen bei einem Code teils mehrere Einheiten. Basiseinheit ist vermutlich s bzw. Ohm.

| Code | Einheit |
|---|---|
| 0x01 | % |
| 0x02 | °C |
| 0x03 | A |
| 0x06 | h |
| 0x07 | Hz |
| 0x08 | kWh |
| 0x0A | ms |
| 0x0B | MOhm, kOhm, mOhm |
| 0x0D | min, s |
| 0x0E | V |
| 0x0F | VA |
| 0x10 | var |
| 0x12 | W |
| 0x13 | Wh |
| 0x22 | min |
| 0x10DA | p.u. |
| 0x119C | %/s |
| 0x121B | %/min |
| 0x155A | Hz/s |

## Tag-Wörterbuch

Texte aus der Weboberfläche (deutsch), abgeleitet aus Auswahlfeldern mit genau einem aktiven Tag.

| Tag | Text |
|---|---|
| 27 | Sondereinstellung |
| 295 | MPP |
| 303 | Aus |
| 307 | Ok |
| 308 | Ein |
| 311 | Offen |
| 327 | Phase L2 |
| 388 | Status Betrieb |
| 461 | SMA |
| 777 | Deutsch |
| 803 | inaktiv |
| 884 | nicht aktiv |
| 885 | keine |
| 886 | keine |
| 887 | keine |
| 924 | RS485-Schnittstelle |
| 1041 | Übererregt |
| 1042 | Untererregt |
| 1079 | Externe Wirkleistungsvorgabe |
| 1129 | Ja |
| 1130 | Nein |
| 1205 | Netznennspannung |
| 1265 | Eingeschränkte dynamische Netzstützung |
| 1295 | Standby |
| 1349 | Steuerung über Kommunikation |
| 1438 | Automatik |
| 1467 | Start |
| 1721 | 100 Mbit/s |
| 1725 | Keine Verbindung |
| 1727 | Vollduplex |
| 1785 | Lithium-Ionen (Li-Ion) |
| 2293 | Batterie entladen |
| 2340 | LG Chem |
| 2506 | Werte beibehalten |
| 2507 | Rückfallwerte übernehmen |
| 2531 | Energiesparmodus |
| 2616 | Ersatzstrombereich |
| 3324 | WPA2 |
| 3326 | Interne Antenne |
| 3366 | Kein Scan durchgeführt |
| 3547 | Wechselrichter |
| 3585 | Kein Selbsttest gesetzt |
| 3665 | 1200 bit/s |
| 4330 | unverschlüsselt |
| 4354 | Maximale Wirkleistungsabgabe |
| 4398 | Blindleistungsverfahren bei Nullwirkleistung |
| 4405 | Maximale Wirkleistung WMax |
| 4430 | Außenleiterspannung |
| 4431 | Strangspannung |
| 4432 | Außenleiter- und Strangspannung |
| 4443 | Momentanleistung |
| 4479 | Version 3 |
| 4509 | Auslöseschwelle Gleichstromüberwachung in A |
| 4520 | Mittelwert der Strangspannungen |
| 4583 | Verfahren beibehalten |
| 4824 | Dynamisch mit automatischer Abschaltung |
| 5182 | Standard (empfohlen) |
| 5305 | Batterie A |
| 7584 | [DE] VDE-AR-N4105:2018 Erzeuger >4,6 kVA |
| 7587 | [DE] VDE-AR-N4105:2018 Speicher ≤ 4,6kVA |
| 8001 | Solar-Wechselrichter |
| 8007 | Batterie-Wechselrichter |
| 9327 | SMA Energy Meter |
| 9345 | SUNNY TRIPOWER 5.0 |
| 9356 | SBS3.7-10 |
| 9499 | (UTC-AUTO) Automatisch über SMA Protokoll |
