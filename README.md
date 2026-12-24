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

The password is read from `SPEEDWIRE_PASSWORD` only, set in the environment or in a `.env` file in the current directory. The environment takes precedence. `-installer` logs in as installer.

Use [speedwire-scan](https://github.com/evcc-io/speedwire-scan) to scan a device for datapoints or probe for request objects.

## Writing parameters

Experimental: confirmed for a single unsigned parameter of a Sunny Boy only.

```bash
SPEEDWIRE_PASSWORD=… go run ./cmd/speedwire write -installer -host 192.0.2.10 PCC.WMax same
```

This only shows the change and the packet. With `-execute` the command saves all parameters to the user's configuration folder, sends the change once, reads the parameter back and lists every other parameter that changed. `same` stands for the current value. Devices do not answer the write command, so only a changed value shows that it worked. A parameter may be readable as user but need the installer login (`-installer`) for writing, as `PCC.WMax` does. The device silently ignores the change otherwise.

In the library, `Client.PrepareWrite` reads and checks a parameter and `PendingWrite.Execute` sends the change. The value must be within the limits reported by the device. Only released parameters can be written, currently `PCC.WMax` while `PCC.WMaxMod` is off, so that the value has no effect. Selections, signed values and parameters protected by the Grid Guard code are not supported.

## Datapoint map

The [datapoint map](https://github.com/evcc-io/speedwire-scan/blob/main/lri/README.md) (German) in speedwire-scan documents request objects, record formats, login levels and every known LRI. Run `go generate ./catalog` to update the catalog from it.

## Acknowledgements

Thanks to Benjamin Böhmke for [sunny](https://gitlab.com/bboehmke/sunny), which served as the model for this library.

## License

MIT, see [LICENSE](LICENSE).
