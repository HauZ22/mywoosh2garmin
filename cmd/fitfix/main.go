// Command fitfix repairs one MyWhoosh FIT file: stdin → stdout, log → stderr.
// It needs neither network access nor credentials, so other services can use
// the repair without the rest of this project.
//
//	fitfix -serial 3400000001 -utc-offset 3600 < ride.fit > fixed.fit
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"mywhoosh2garmin/internal/device"
	"mywhoosh2garmin/internal/fitfix"
)

// maxInput caps the file size (a multi-hour ride is well below 5 MB).
const maxInput = 64 << 20

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "fitfix:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out, logw io.Writer) error {
	fs := flag.NewFlagSet("fitfix", flag.ContinueOnError)
	fs.SetOutput(logw)
	serial := fs.Uint64("serial", 0, "unit ID of the virtual fenix 6S (required, not the one of your own watch)")
	offset := fs.Int("utc-offset", 0, "offset of the ride's local time to UTC in seconds")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *serial == 0 || *serial >= 1<<32-1 {
		return fmt.Errorf("-serial must be between 1 and %d", uint64(1<<32-2))
	}
	if *offset < -14*3600 || *offset > 14*3600 {
		return fmt.Errorf("-utc-offset out of range")
	}

	data, err := io.ReadAll(io.LimitReader(in, maxInput+1))
	if err != nil {
		return err
	}
	if len(data) > maxInput {
		return fmt.Errorf("file larger than %d MB", maxInput>>20)
	}

	id := device.Identity{
		Name:            device.DefaultName,
		Product:         device.DefaultProduct,
		SerialNumber:    uint32(*serial),
		SoftwareVersion: device.DefaultSoftwareVersion,
	}
	fixed, err := fitfix.FixFit(data, id, time.FixedZone("local", *offset), func(f string, a ...interface{}) {
		fmt.Fprintf(logw, f+"\n", a...)
	})
	if err != nil {
		return err
	}
	_, err = io.Copy(out, bytes.NewReader(fixed))
	return err
}
