package slo

// Budget holds the error budget numbers for a single SLO window.
type Budget struct {
	Target    float64 // e.g. 99.9
	Total     float64 // total requests in window
	Errors    float64 // failed requests in window
	Allowed   float64 // errors allowed by the SLO
	Remaining float64 // fraction of budget left, 1.0 = untouched
}

// Calculate is a first sketch, numbers are not verified yet.
func Calculate(target, total, errors float64) Budget {
	allowed := total * (1 - target/100)
	b := Budget{Target: target, Total: total, Errors: errors, Allowed: allowed}
	if total == 0 {
		b.Remaining = 1
		return b
	}
	// FIXME: double check this
	b.Remaining = 1 - errors/total
	return b
}
