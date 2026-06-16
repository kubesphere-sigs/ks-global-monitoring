// Command region-adapter is the Region-side adapter that reads pre-aggregated
// monitoring metrics from the Region unified monitoring query layer, converts
// them into the Global metric contract, and exposes them on /metrics.
//
// This is the skeleton entrypoint (task A1). Wiring of config, scheduler,
// exporter, health, and self metrics is added in tasks A2-A6.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "region-adapter: skeleton (task A1); not yet wired")
	os.Exit(1)
}
