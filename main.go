package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/monijoker/sre-toolkit/prom"
	"github.com/monijoker/sre-toolkit/slo"
)

func main() {
	promURL := flag.String("prometheus", "http://localhost:9090", "Prometheus base URL")
	target := flag.Float64("target", 99.9, "SLO target in percent")
	window := flag.String("window", "30d", "SLO window, Prometheus duration")
	totalQ := flag.String("total", "", "PromQL for total requests ($window is replaced)")
	errorsQ := flag.String("errors", "", "PromQL for failed requests ($window is replaced)")
	flag.Parse()

	if *target <= 0 || *target >= 100 {
		fmt.Fprintln(os.Stderr, "target must be between 0 and 100")
		os.Exit(1)
	}
	if *totalQ == "" || *errorsQ == "" {
		fmt.Fprintln(os.Stderr, "both -total and -errors are required")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := prom.NewClient(*promURL)
	total, err := client.QueryScalar(ctx, strings.ReplaceAll(*totalQ, "$window", *window))
	if err != nil {
		fmt.Fprintln(os.Stderr, "total query:", err)
		os.Exit(1)
	}
	errs, err := client.QueryScalar(ctx, strings.ReplaceAll(*errorsQ, "$window", *window))
	if err != nil {
		fmt.Fprintln(os.Stderr, "errors query:", err)
		os.Exit(1)
	}

	b := slo.Calculate(*target, total, errs)
	fmt.Printf("target:    %.3f%%\n", b.Target)
	fmt.Printf("requests:  %.0f\n", b.Total)
	fmt.Printf("errors:    %.0f (allowed %.0f)\n", b.Errors, b.Allowed)
	fmt.Printf("remaining: %.1f%%\n", b.Remaining*100)
}
