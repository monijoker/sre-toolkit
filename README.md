# sre-toolkit

Small utility for checking SLOs and error budgets from Prometheus metrics.

> **Experimental.** Personal side project. The math is simple and the output
> format may change at any time. Don't wire it into anything important.

## What it does

Runs two instant queries against Prometheus (total requests and failed
requests over the SLO window) and prints how much of the error budget is left:

    allowed errors = total * (1 - target/100)
    budget left    = (allowed - errors) / allowed

## Build

    go build -o sre-toolkit .

Requires Go 1.13+.

## Usage

    ./sre-toolkit \
      -prometheus http://localhost:9090 \
      -target 99.9 \
      -window 30d \
      -total  'sum(increase(http_requests_total{job="api"}[$window]))' \
      -errors 'sum(increase(http_requests_total{job="api",code=~"5.."}[$window]))'

`$window` in the queries is replaced with the value of `-window`.

Example output:

    default                  target 99.900%  errors 512 / 1204 allowed  budget left 57.5%

### Config file

Several SLOs can be checked at once from a yaml file, see
[`slo.example.yaml`](slo.example.yaml):

    ./sre-toolkit -config slo.example.yaml

Flags other than `-config` are ignored when a config file is given.

## TODO

- [ ] burn rate alerts (1h / 6h windows)
- [ ] latency SLOs
- [ ] non-zero exit code when the budget is exhausted
