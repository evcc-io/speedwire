# speedwire

Go library for SMA devices via Speedwire (SMA Data2+, UDP 9522): inverters, Sunny Boy Storage and Sunny Home Manager.

- Sessions with user or installer login, renewed automatically
- Reads any request object and LRI range, including responses split over several packets
- Decodes measurements, counters, parameters with min/max, selections, texts and LRI descriptors
- Catalog of 800+ datapoints with SMA channel name, unit, factor and the login level they need, generated from [docs](docs/README.md)
- Energy Meter and Home Manager multicast telegrams
- Writing parameters (experimental, see below)

```go
conn, err := speedwire.Listen("")
client, err := speedwire.Dial(ctx, conn, "192.0.2.10")
err = client.Login(ctx, speedwire.LevelUser, password)

d, _ := catalog.ByName("Inverter.WLim")
recs, err := client.ReadLRI(ctx, d.Object(), d.LRI)
fmt.Println(d.Scale(recs[0].Value), d.Unit)
```

## Command line

```bash
go run ./cmd/speedwire discover
SPEEDWIRE_PASSWORD=… go run ./cmd/speedwire read -host 192.0.2.10 Inverter.WLim 5100:263F
go run ./cmd/speedwire scan -host 192.0.2.10 -obj 5100 -from 2600 -to 26ff > scan.txt
go run ./cmd/speedwire probe -host 192.0.2.10
```

The password is read from `SPEEDWIRE_PASSWORD` only. `-installer` logs in as installer.

## Writing parameters

`Client.Write`, `SetValue` and `SetTag` send command `0x0A` with the LRI as range and a record of header and value. The layout is derived from the time-set command and not yet confirmed for parameters. Grid-relevant parameters additionally need the Grid Guard code, which is not supported. Always read the parameter back after writing.

## Datapoint map

[docs/README.md](docs/README.md) (German) documents request objects, record formats, login levels and every known LRI. It is generated from scans and web UI exports, see the maintenance section there.

## Acknowledgements

Thanks to Benjamin Böhmke for [sunny](https://gitlab.com/bboehmke/sunny), which served as the model for this library.

## License

MIT, see [LICENSE](LICENSE).
