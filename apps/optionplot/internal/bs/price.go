// Package bs prices a European call and put on a stock that pays no dividends,
// and builds the plot series from the 2016 Shiny course project.
package bs

import "math"

// Params are the five inputs of the original sidebar.
// Rate and Sigma are decimals: 0.05 is 5 percent, 0.20 is 20 percent volatility.
// Time is years to expiration.
type Params struct {
	Spot   float64 `json:"st"`
	Strike float64 `json:"k"`
	Rate   float64 `json:"r"`
	Sigma  float64 `json:"sigma"`
	Time   float64 `json:"t"`
}

func (p Params) Validate() error {
	switch {
	case !finite(p.Spot) || p.Spot <= 0:
		return errSpot
	case !finite(p.Strike) || p.Strike <= 0:
		return errStrike
	case !finite(p.Rate) || p.Rate < 0 || p.Rate > 1:
		return errRate
	case !finite(p.Sigma) || p.Sigma < 0 || p.Sigma > 1:
		return errSigma
	case !finite(p.Time) || p.Time < 0 || p.Time > 20:
		return errTime
	default:
		return nil
	}
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// Call is the Black-Scholes price. With zero volatility or zero time it is
// the discounted intrinsic value, which is the limit of the formula.
func Call(st, k, r, sigma, t float64) float64 {
	if st <= 0 || k <= 0 || !finite(st) || !finite(k) {
		return 0
	}
	d1, d2, ok := factors(st, k, r, sigma, t)
	if !ok {
		return math.Max(st-k*math.Exp(-r*t), 0)
	}
	return st*normCDF(d1) - k*math.Exp(-r*t)*normCDF(d2)
}

// Put is the Black-Scholes price of the European put.
func Put(st, k, r, sigma, t float64) float64 {
	if st <= 0 || k <= 0 || !finite(st) || !finite(k) {
		return 0
	}
	d1, d2, ok := factors(st, k, r, sigma, t)
	if !ok {
		return math.Max(k*math.Exp(-r*t)-st, 0)
	}
	return k*math.Exp(-r*t)*normCDF(-d2) - st*normCDF(-d1)
}

// DeltaCall is ∂C/∂S.
func DeltaCall(st, k, r, sigma, t float64) float64 {
	d1, _, ok := factors(st, k, r, sigma, t)
	if !ok {
		return stepCall(st, k, r, t)
	}
	return normCDF(d1)
}

// DeltaPut is ∂P/∂S, which is delta of the call minus one.
func DeltaPut(st, k, r, sigma, t float64) float64 {
	return DeltaCall(st, k, r, sigma, t) - 1
}

// Gamma is ∂²V/∂S². It is the same for the call and the put.
func Gamma(st, k, r, sigma, t float64) float64 {
	d1, _, ok := factors(st, k, r, sigma, t)
	if !ok {
		return 0
	}
	return normPDF(d1) / (st * sigma * math.Sqrt(t))
}

// Vega is ∂V/∂σ for σ in decimal form (a move from 0.20 to 1.20, not one percentage point).
func Vega(st, k, r, sigma, t float64) float64 {
	d1, _, ok := factors(st, k, r, sigma, t)
	if !ok {
		return 0
	}
	return normPDF(d1) * st * math.Sqrt(t)
}

// RhoCall is ∂C/∂r for r in decimal form.
func RhoCall(st, k, r, sigma, t float64) float64 {
	_, d2, ok := factors(st, k, r, sigma, t)
	scale := k * t * math.Exp(-r*t)
	if !ok {
		return scale * stepCall(st, k, r, t)
	}
	return scale * normCDF(d2)
}

// RhoPut is ∂P/∂r.
func RhoPut(st, k, r, sigma, t float64) float64 {
	_, d2, ok := factors(st, k, r, sigma, t)
	scale := k * t * math.Exp(-r*t)
	if !ok {
		return -scale * (1 - stepCall(st, k, r, t))
	}
	return -scale * normCDF(-d2)
}

// ThetaCall is how the call changes as calendar time passes, per year.
// The original formula differentiates against the passage of time, not against
// a longer time to expiry.
func ThetaCall(st, k, r, sigma, t float64) float64 {
	d1, d2, ok := factors(st, k, r, sigma, t)
	if !ok {
		return -r * k * math.Exp(-r*t) * stepCall(st, k, r, t)
	}
	return -st*normPDF(d1)*sigma/(2*math.Sqrt(t)) - r*k*math.Exp(-r*t)*normCDF(d2)
}

// ThetaPut is how the put changes as calendar time passes, per year.
func ThetaPut(st, k, r, sigma, t float64) float64 {
	d1, d2, ok := factors(st, k, r, sigma, t)
	if !ok {
		return r * k * math.Exp(-r*t) * (1 - stepCall(st, k, r, t))
	}
	return -st*normPDF(d1)*sigma/(2*math.Sqrt(t)) + r*k*math.Exp(-r*t)*normCDF(-d2)
}

// factors returns d1 and d2. ok is false when the formula would divide by zero,
// which is the zero-volatility or zero-time limit.
func factors(st, k, r, sigma, t float64) (d1, d2 float64, ok bool) {
	if st <= 0 || k <= 0 || sigma <= 0 || t <= 0 {
		return 0, 0, false
	}
	vol := sigma * math.Sqrt(t)
	if vol < 1e-12 || !finite(vol) {
		return 0, 0, false
	}
	d1 = (math.Log(st/k) + (r+0.5*sigma*sigma)*t) / vol
	d2 = d1 - vol
	if !finite(d1) || !finite(d2) {
		return 0, 0, false
	}
	return d1, d2, true
}

// stepCall is the zero-volatility delta: 1 when the forward is above the
// strike, 0 when it is below, and 1/2 when they meet.
func stepCall(st, k, r, t float64) float64 {
	m := st - k*math.Exp(-r*t)
	switch {
	case m > 0:
		return 1
	case m < 0:
		return 0
	default:
		return 0.5
	}
}

func normCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

func normPDF(x float64) float64 {
	return math.Exp(-0.5*x*x) / math.Sqrt(2*math.Pi)
}
