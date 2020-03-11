package slo

// Budget holds the error budget numbers for a single SLO window.
type Budget struct {
	Target    float64 // e.g. 99.9
	Total     float64 // total requests in window
	Errors    float64 // failed requests in window
	Allowed   float64 // errors allowed by the SLO
	Remaining float64 // fraction of budget left, 1.0 = untouched
}

// Calculate returns the error budget for the given SLO target (in percent),
// total number of requests and number of failed requests in the window.
// Remaining goes below zero when the budget is overspent.
func Calculate(target, total, errors float64) Budget {
	allowed := total * (1 - target/100)
	b := Budget{Target: target, Total: total, Errors: errors, Allowed: allowed}
	if total == 0 {
		// no traffic, nothing burned
		b.Remaining = 1
		return b
	}
	if allowed <= 0 {
		b.Remaining = 0
		return b
	}
	b.Remaining = (allowed - errors) / allowed
	return b
}
