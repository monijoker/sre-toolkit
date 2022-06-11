package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/monijoker/sre-toolkit/config"
	"github.com/monijoker/sre-toolkit/prom"
	"github.com/monijoker/sre-toolkit/slo"
)

func main() {
	cfgPath := flag.String("config", "", "path to yaml config with SLO definitions")
	promURL := flag.String("prometheus", "http://localhost:9090", "Prometheus base URL")
	target := flag.Float64("target", 99.9, "SLO target in percent")
	window := flag.String("window", "30d", "SLO window, Prometheus duration")
	totalQ := flag.String("total", "", "PromQL for total requests ($window is replaced)")
	errorsQ := flag.String("errors", "", "PromQL for failed requests ($window is replaced)")
	flag.Parse()

	// either a config file with several SLOs, or a single SLO from flags
	var cfg *config.Config
	if *cfgPath != "" {
		var err error
		cfg, err = config.Load(*cfgPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		cfg = &config.Config{
			Prometheus: *promURL,
			SLOs: []config.SLO{{
				Name:        "default",
				Target:      *target,
				Window:      *window,
				TotalQuery:  *totalQ,
				ErrorsQuery: *errorsQ,
			}},
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := prom.NewClient(cfg.Prometheus)
	failed := false
	for _, s := range cfg.SLOs {
		b, err := check(ctx, client, s)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", s.Name, err)
			failed = true
			continue
		}
		fmt.Printf("%-24s target %.3f%%  errors %.0f / %.0f allowed  budget left %.1f%%\n",
			s.Name, b.Target, b.Errors, b.Allowed, b.Remaining*100)
	}
	if failed {
		os.Exit(1)
	}
}

// check runs both queries for one SLO and calculates its budget.
func check(ctx context.Context, c *prom.Client, s config.SLO) (slo.Budget, error) {
	if s.Target <= 0 || s.Target >= 100 {
		return slo.Budget{}, fmt.Errorf("target must be between 0 and 100")
	}
	if s.TotalQuery == "" || s.ErrorsQuery == "" {
		return slo.Budget{}, fmt.Errorf("total and errors queries are required")
	}
	total, err := c.QueryScalar(ctx, strings.ReplaceAll(s.TotalQuery, "$window", s.Window))
	if err != nil {
		return slo.Budget{}, fmt.Errorf("total query: %w", err)
	}
	errs, err := c.QueryScalar(ctx, strings.ReplaceAll(s.ErrorsQuery, "$window", s.Window))
	if err != nil {
		return slo.Budget{}, fmt.Errorf("errors query: %w", err)
	}
	return slo.Calculate(s.Target, total, errs), nil
}
