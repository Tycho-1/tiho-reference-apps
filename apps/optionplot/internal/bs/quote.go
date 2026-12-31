package bs

import "math"

// nPoints matches the spirit of the original 1,000-point sweeps closely enough
// for a smooth line, without sending a huge payload to the browser.
const nPoints = 400

// Curve is one ggplot-style line: x from just above 0 to twice the input
// the panel is built around, so that input sits in the middle.
type Curve struct {
	Title       string    `json:"title"`
	XLab        string    `json:"xlab"`
	YLab        string    `json:"ylab"`
	Marker      float64   `json:"marker"`
	MarkerLabel string    `json:"markerLabel"`
	X           []float64 `json:"x"`
	Y           []float64 `json:"y"`
}

// Quote is everything the original tabs rendered for one set of inputs.
type Quote struct {
	Call         float64 `json:"call"`
	Put          float64 `json:"put"`
	DiscountedK  float64 `json:"discountedK"`
	CallPlusK    float64 `json:"callPlusK"`
	PutPlusStock float64 `json:"putPlusStock"`
	Spot         float64 `json:"st"`
	Strike       float64 `json:"k"`
	Rate         float64 `json:"r"`
	Sigma        float64 `json:"sigma"`
	Time         float64 `json:"t"`

	Profit                 []Curve `json:"profit"`
	SensitivitySpotStrike  []Curve `json:"sensitivitySpotStrike"`
	SensitivityVolRateTime []Curve `json:"sensitivityVolRateTime"`
	GreeksI                []Curve `json:"greeksI"`
	GreeksII               []Curve `json:"greeksII"`
}

// Build evaluates prices, put-call parity, and every plot series.
func Build(p Params) (Quote, error) {
	if err := p.Validate(); err != nil {
		return Quote{}, err
	}

	call := Call(p.Spot, p.Strike, p.Rate, p.Sigma, p.Time)
	put := Put(p.Spot, p.Strike, p.Rate, p.Sigma, p.Time)
	discounted := p.Strike * math.Exp(-p.Rate*p.Time)

	q := Quote{
		Call:         call,
		Put:          put,
		DiscountedK:  discounted,
		CallPlusK:    call + discounted,
		PutPlusStock: put + p.Spot,
		Spot:         p.Spot,
		Strike:       p.Strike,
		Rate:         p.Rate,
		Sigma:        p.Sigma,
		Time:         p.Time,
	}

	q.Profit = profitCurves(p, call, put)
	q.SensitivitySpotStrike = spotStrikeCurves(p)
	q.SensitivityVolRateTime = volRateTimeCurves(p)
	q.GreeksI = greeksI(p)
	q.GreeksII = greeksII(p)

	if err := finiteQuote(q); err != nil {
		return Quote{}, err
	}
	return q, nil
}

func profitCurves(p Params, call, put float64) []Curve {
	xs := sweep(p.Strike)
	longCall := curve("Profit of a long call", "Price of the underlying", "K", p.Strike, xs, func(x float64) float64 {
		if x < p.Strike {
			return -call
		}
		return -call + x - p.Strike
	})
	longPut := curve("Profit of a long put", "Price of the underlying", "K", p.Strike, xs, func(x float64) float64 {
		if x > p.Strike {
			return -put
		}
		return -put + p.Strike - x
	})
	return []Curve{
		longCall,
		opposite(longCall, "Profit of a short call"),
		longPut,
		opposite(longPut, "Profit of a short put"),
	}
}

func spotStrikeCurves(p Params) []Curve {
	spotX := sweep(p.Spot)
	strikeX := sweep(p.Strike)
	return []Curve{
		curve("Call option price", "Price of the underlying stock", "S", p.Spot, spotX, func(x float64) float64 {
			return Call(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Put option price", "Price of the underlying stock", "S", p.Spot, spotX, func(x float64) float64 {
			return Put(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Call option price", "Strike price", "K", p.Strike, strikeX, func(x float64) float64 {
			return Call(p.Spot, x, p.Rate, p.Sigma, p.Time)
		}),
		curve("Put option price", "Strike price", "K", p.Strike, strikeX, func(x float64) float64 {
			return Put(p.Spot, x, p.Rate, p.Sigma, p.Time)
		}),
	}
}

func volRateTimeCurves(p Params) []Curve {
	sigX := sweep(p.Sigma)
	rateX := sweep(p.Rate)
	timeX := sweep(p.Time)
	return []Curve{
		curve("Call option price", "Volatility", "σ", p.Sigma, sigX, func(x float64) float64 {
			return Call(p.Spot, p.Strike, p.Rate, x, p.Time)
		}),
		curve("Put option price", "Volatility", "σ", p.Sigma, sigX, func(x float64) float64 {
			return Put(p.Spot, p.Strike, p.Rate, x, p.Time)
		}),
		curve("Call option price", "Interest rate", "r", p.Rate, rateX, func(x float64) float64 {
			return Call(p.Spot, p.Strike, x, p.Sigma, p.Time)
		}),
		curve("Put option price", "Interest rate", "r", p.Rate, rateX, func(x float64) float64 {
			return Put(p.Spot, p.Strike, x, p.Sigma, p.Time)
		}),
		// The 2016 app passed this sweep into the volatility argument and left
		// time fixed. The axis title was time, so time is the variable here.
		curve("Call option price", "Time to expiration", "T", p.Time, timeX, func(x float64) float64 {
			return Call(p.Spot, p.Strike, p.Rate, p.Sigma, x)
		}),
		curve("Put option price", "Time to expiration", "T", p.Time, timeX, func(x float64) float64 {
			return Put(p.Spot, p.Strike, p.Rate, p.Sigma, x)
		}),
	}
}

func greeksI(p Params) []Curve {
	xs := sweep(p.Spot)
	return []Curve{
		curve("Delta of a call option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return DeltaCall(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Delta of a put option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return DeltaPut(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Gamma of an option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return Gamma(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Vega of an option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return Vega(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
	}
}

func greeksII(p Params) []Curve {
	xs := sweep(p.Spot)
	return []Curve{
		curve("Rho of a call option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return RhoCall(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Rho of a put option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return RhoPut(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Theta of a call option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return ThetaCall(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
		curve("Theta of a put option", "Stock price", "S", p.Spot, xs, func(x float64) float64 {
			return ThetaPut(x, p.Strike, p.Rate, p.Sigma, p.Time)
		}),
	}
}

func curve(title, xlab, markerLabel string, marker float64, xs []float64, f func(float64) float64) Curve {
	ys := make([]float64, len(xs))
	for i, x := range xs {
		ys[i] = f(x)
	}
	return Curve{
		Title:       title,
		XLab:        xlab,
		YLab:        title,
		Marker:      marker,
		MarkerLabel: markerLabel,
		X:           xs,
		Y:           ys,
	}
}

func opposite(c Curve, title string) Curve {
	ys := make([]float64, len(c.Y))
	for i, y := range c.Y {
		ys[i] = -y
	}
	c.Title = title
	c.YLab = title
	c.Y = ys
	return c
}

// sweep reproduces 2 * (i/n) * anchor for i = 1..n. A zero anchor (a zero
// rate, volatility, or time) opens a window out to 2 so the chart is not a
// single point.
func sweep(anchor float64) []float64 {
	span := anchor
	if span <= 0 {
		span = 1
	}
	xs := make([]float64, nPoints)
	for i := 1; i <= nPoints; i++ {
		xs[i-1] = 2 * span * float64(i) / float64(nPoints)
	}
	return xs
}

func finiteQuote(q Quote) error {
	values := []float64{q.Call, q.Put, q.DiscountedK, q.CallPlusK, q.PutPlusStock}
	curves := make([]Curve, 0, 22)
	curves = append(curves, q.Profit...)
	curves = append(curves, q.SensitivitySpotStrike...)
	curves = append(curves, q.SensitivityVolRateTime...)
	curves = append(curves, q.GreeksI...)
	curves = append(curves, q.GreeksII...)
	for _, c := range curves {
		values = append(values, c.X...)
		values = append(values, c.Y...)
	}
	for _, v := range values {
		if !finite(v) {
			return errNonFinite
		}
	}
	return nil
}
