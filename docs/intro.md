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
