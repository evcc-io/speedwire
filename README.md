# speedwire

Go library for SMA devices via Speedwire (SMA Data2+, UDP 9522): inverters, Sunny Boy Storage and Sunny Home Manager.

- Sessions with user or installer login, renewed automatically
- Reads any request object and LRI range, including responses split over several packets
- Decodes measurements, counters, parameters with min/max, selections, texts and LRI descriptors
- Catalog of 800+ datapoints with SMA channel name, unit, factor and the login level they need, generated from the [datapoint map](https://github.com/evcc-io/speedwire-scan/blob/main/lri/README.md)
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

A client may be used concurrently. It logs in again when the session expires, `speedwire.WithoutRelogin()` turns that off. A rejected password is never repeated.

## Command line

```bash
go run ./cmd/speedwire discover
SPEEDWIRE_PASSWORD=… go run ./cmd/speedwire read -host 192.0.2.10 Inverter.WLim 5100:263F
```

The password is read from `SPEEDWIRE_PASSWORD` only. `-installer` logs in as installer.

Use [speedwire-scan](https://github.com/evcc-io/speedwire-scan) to scan a device for datapoints or probe for request objects.

## Writing parameters

`Client.Write`, `SetValue` and `SetTag` send command `0x0A` with the LRI as range and a record of header and value. The layout is derived from the time-set command and not yet confirmed for parameters. Grid-relevant parameters additionally need the Grid Guard code, which is not supported. Always read the parameter back after writing.

## Datapoint map

The [datapoint map](https://github.com/evcc-io/speedwire-scan/blob/main/lri/README.md) (German) in speedwire-scan documents request objects, record formats, login levels and every known LRI. Run `go generate ./catalog` to update the catalog from it.

## Acknowledgements

Thanks to Benjamin Böhmke for [sunny](https://gitlab.com/bboehmke/sunny), which served as the model for this library.

## License

MIT, see [LICENSE](LICENSE).
