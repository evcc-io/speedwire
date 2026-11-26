// Command speedwire discovers, reads, scans and writes SMA devices via Speedwire.
//
// The password is taken from SPEEDWIRE_PASSWORD, never from the command line.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/evcc-io/speedwire"
	"github.com/evcc-io/speedwire/catalog"
	"github.com/evcc-io/speedwire/proto"
)

const usage = `usage: speedwire <command> [flags]

commands:
  discover   list devices answering the discovery request
  meter      print energy meter telegrams
  read       read datapoints by name or OBJECT:LRI
  scan       read LRI ranges and print raw responses (input for docs/tools)
  probe      find request objects the device knows
  write      set a parameter (experimental)

environment:
  SPEEDWIRE_PASSWORD   device password, login is skipped if empty
`

func main() {
	log.SetFlags(0)

	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	cmd, args := os.Args[1], os.Args[2:]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	iface := fs.String("i", "", "network interface")
	debug := fs.Bool("debug", false, "log packets")
	timeout := fs.Duration("t", 3*time.Second, "timeout")

	var host *string
	var installer *bool
	if cmd != "discover" && cmd != "meter" {
		host = fs.String("host", "", "device address")
		installer = fs.Bool("installer", false, "log in as installer")
	}

	var (
		objs, from, to, rng *string
		step                *int
		class               *int
		yes                 *bool
	)
	switch cmd {
	case "scan":
		objs = fs.String("obj", "5100,5180,5200,5380,5400,5800", "request objects")
		from = fs.String("from", "0000", "first LRI")
		to = fs.String("to", "ffff", "last LRI")
		step = fs.Int("step", 64, "LRI per request")
	case "probe":
		rng = fs.String("range", "5000-5fff", "object range")
	case "write":
		class = fs.Int("class", 0, "class (instance) of the LRI")
		yes = fs.Bool("yes", false, "confirm the write")
	}
	_ = fs.Parse(args)

	var opts []speedwire.Option
	if *debug {
		opts = append(opts, speedwire.WithLogger(log.New(os.Stderr, "", log.Lmicroseconds)))
	}

	conn, err := speedwire.Listen(*iface, opts...)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ctx := context.Background()

	switch cmd {
	case "discover":
		ctx, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		ips, err := conn.Discover(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, ip := range ips {
			id := ""
			if c, err := speedwire.Dial(ctx, conn, ip.String()); err == nil {
				id = c.ID().String()
				c.Close()
			}
			fmt.Println(ip, id)
		}
		return

	case "meter":
		ctx, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		for m := range conn.EnergyMeters(ctx) {
			fmt.Printf("# %s ticker=%d\n", m.ID, m.Ticker)
			for o, v := range m.Values {
				fmt.Printf("%s %d\n", o, v)
			}
		}
		return
	}

	if *host == "" {
		log.Fatal("missing -host")
	}

	dctx, cancel := context.WithTimeout(ctx, *timeout)
	c, err := speedwire.Dial(dctx, conn, *host)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	fmt.Printf("# %s %s\n", *host, c.ID())

	if pw := os.Getenv("SPEEDWIRE_PASSWORD"); pw != "" {
		level := speedwire.LevelUser
		if *installer {
			level = speedwire.LevelInstaller
		}
		lctx, cancel := context.WithTimeout(ctx, *timeout)
		err := c.Login(lctx, level, pw)
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("# login %s\n", level)
	}

	call := func(f func(ctx context.Context) error) error {
		ctx, cancel := context.WithTimeout(ctx, *timeout)
		defer cancel()
		return f(ctx)
	}

	switch cmd {
	case "read":
		for _, arg := range fs.Args() {
			obj, lri, err := parseDatapoint(arg)
			if err != nil {
				log.Fatal(err)
			}
			var recs []proto.Record
			err = call(func(ctx context.Context) (err error) {
				recs, err = c.ReadLRI(ctx, obj, lri)
				return err
			})
			if err != nil {
				fmt.Printf("%04X:%04X %v\n", obj, lri, err)
				continue
			}
			for _, r := range recs {
				fmt.Println(format(obj, r))
			}
		}

	case "scan":
		first, last := hex(*from), hex(*to)
		for _, o := range strings.Split(*objs, ",") {
			obj := uint16(hex(o))
			for lri := first; lri <= last; lri += uint32(*step) {
				end := min(lri+uint32(*step)-1, last)
				var packets []*proto.DeviceData
				err := call(func(ctx context.Context) (err error) {
					packets, err = c.ReadPackets(ctx, obj, lri<<8, end<<8|0xFF)
					return err
				})
				if err != nil {
					fmt.Printf("%04x %06x-%06x ERR %v\n", obj, lri<<8, end<<8|0xFF, err)
				}
				for _, p := range packets {
					fmt.Printf("%04x %06x-%06x pc=%d params=%x raw(%d)=% x\n", obj, lri<<8, end<<8|0xFF, p.PacketCount, p.Parameters, len(p.Payload), p.Payload)
				}
			}
		}

	case "probe":
		a, b, _ := strings.Cut(*rng, "-")
		for obj := hex(a); obj <= hex(b); obj++ {
			err := call(func(ctx context.Context) error {
				_, err := c.ReadPackets(ctx, uint16(obj), 0, 0xFF)
				return err
			})
			if !errors.Is(err, speedwire.ErrUnknownObject) {
				fmt.Printf("%04x %v\n", obj, status(err))
			}
		}

	case "write":
		if fs.NArg() != 2 {
			log.Fatal("usage: speedwire write -host HOST [-installer] [-class N] -yes NAME|OBJECT:LRI VALUE")
		}
		if !*yes {
			log.Fatal("writing parameters is experimental, confirm with -yes")
		}

		d, err := lookup(fs.Arg(0))
		if err != nil {
			log.Fatal(err)
		}

		err = call(func(ctx context.Context) error {
			if d.Kind == proto.KindTags {
				tag, err := strconv.ParseUint(fs.Arg(1), 10, 32)
				if err != nil {
					return err
				}
				return c.SetTag(ctx, d, uint8(*class), uint32(tag))
			}
			v, err := strconv.ParseFloat(fs.Arg(1), 64)
			if err != nil {
				return err
			}
			return c.SetValue(ctx, d, uint8(*class), v)
		})
		if err != nil {
			log.Fatal(err)
		}

		var recs []proto.Record
		if err := call(func(ctx context.Context) (err error) {
			recs, err = c.ReadLRI(ctx, d.Object(), d.LRI)
			return err
		}); err != nil {
			log.Fatal(err)
		}
		for _, r := range recs {
			fmt.Println(format(d.Object(), r))
		}

	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

func hex(s string) uint32 {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 32)
	if err != nil {
		log.Fatalf("invalid hex value %q", s)
	}
	return uint32(v)
}

func status(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

// parseDatapoint accepts a channel name or OBJECT:LRI in hex.
func parseDatapoint(s string) (uint16, uint16, error) {
	if o, l, ok := strings.Cut(s, ":"); ok {
		return uint16(hex(o)), uint16(hex(l)), nil
	}
	d, ok := catalog.ByName(s)
	if !ok {
		return 0, 0, fmt.Errorf("unknown datapoint %q", s)
	}
	return d.Object(), d.LRI, nil
}

func lookup(s string) (catalog.Datapoint, error) {
	obj, lri, err := parseDatapoint(s)
	if err != nil {
		return catalog.Datapoint{}, err
	}
	d, ok := catalog.LookupObject(obj, lri)
	if !ok {
		return d, fmt.Errorf("%04X:%04X not in catalog", obj, lri)
	}
	return d, nil
}

func format(obj uint16, r proto.Record) string {
	d, ok := catalog.LookupObject(obj, r.LRI)
	if !ok {
		return fmt.Sprintf("%04X:%s", obj, r)
	}

	name := fmt.Sprintf("%04X:%04X/%02X %s", obj, r.LRI, r.Class, d.Name)
	switch r.Kind {
	case proto.KindU32, proto.KindS32, proto.KindU64:
		if !r.Valid {
			return name + " NaN"
		}
		s := fmt.Sprintf("%s %s %s", name, strconv.FormatFloat(d.Scale(r.Value), 'f', -1, 64), d.Unit)
		if r.HasMinMax {
			s += fmt.Sprintf(" [%s..%s]", strconv.FormatFloat(d.Scale(r.Min), 'f', -1, 64), strconv.FormatFloat(d.Scale(r.Max), 'f', -1, 64))
		}
		return s
	case proto.KindTags:
		var s []string
		for _, t := range r.Tags {
			txt, _ := catalog.TagText(t.ID)
			if t.Active {
				s = append(s, fmt.Sprintf("*%d %s", t.ID, txt))
			} else {
				s = append(s, fmt.Sprintf("%d %s", t.ID, txt))
			}
		}
		return name + " [" + strings.Join(s, ", ") + "]"
	case proto.KindString:
		return fmt.Sprintf("%s %q", name, r.Text)
	}
	return fmt.Sprintf("%s %s", name, r)
}
