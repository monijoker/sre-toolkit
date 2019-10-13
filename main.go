package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	promURL := flag.String("prometheus", "http://localhost:9090", "Prometheus base URL")
	target := flag.Float64("target", 99.9, "SLO target in percent")
	flag.Parse()

	if *target <= 0 || *target >= 100 {
		fmt.Fprintln(os.Stderr, "target must be between 0 and 100")
		os.Exit(1)
	}

	fmt.Printf("prometheus: %s, slo target: %.3f%%\n", *promURL, *target)
	// TODO: query metrics and calculate error budget
}
