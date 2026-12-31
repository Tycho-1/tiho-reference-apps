package bs

import "math"
import "testing"

func TestQuoteDefaultAndParity(t *testing.T) {
	q, err := Build(Params{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1})
	if err != nil {
		t.Fatal(err)
	}
	almost(t, "call", q.Call, 5.225291786092782, 1e-9)
	almost(t, "parity sums", q.CallPlusK, q.PutPlusStock, 1e-9)

	groups := [][]Curve{q.Profit, q.SensitivitySpotStrike, q.SensitivityVolRateTime, q.GreeksI, q.GreeksII}
	if len(groups[0]) != 4 || len(groups[1]) != 4 || len(groups[2]) != 6 || len(groups[3]) != 4 || len(groups[4]) != 4 {
		t.Fatalf("unexpected panel sizes: %d %d %d %d %d", len(groups[0]), len(groups[1]), len(groups[2]), len(groups[3]), len(groups[4]))
	}
	for _, group := range groups {
		for _, c := range group {
			if len(c.X) != nPoints || len(c.Y) != nPoints {
				t.Fatalf("%s: got %d points", c.Title, len(c.X))
			}
			if c.X[0] <= 0 || c.X[len(c.X)-1] <= c.X[0] {
				t.Fatalf("%s: x range %v .. %v", c.Title, c.X[0], c.X[len(c.X)-1])
			}
		}
	}
}

func TestProfitShape(t *testing.T) {
	p := Params{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1}
	q, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	longCall := q.Profit[0]
	shortCall := q.Profit[1]
	longPut := q.Profit[2]

	for i := range longCall.Y {
		almost(t, "short is the mirror", shortCall.Y[i], -longCall.Y[i], 1e-12)
	}

	_, yLow := nearest(longCall, p.Strike*0.25)
	almost(t, "otm long call", yLow, -q.Call, 1e-9)

	checkedSlope := false
	for i := 1; i < len(longCall.X); i++ {
		if longCall.X[i-1] >= p.Strike {
			almost(t, "call slope", longCall.Y[i]-longCall.Y[i-1], longCall.X[i]-longCall.X[i-1], 1e-9)
			checkedSlope = true
			break
		}
	}
	if !checkedSlope {
		t.Fatal("never reached the strike on the long call")
	}

	checkedPut := false
	for i := 1; i < len(longPut.X); i++ {
		if longPut.X[i] <= p.Strike {
			almost(t, "put slope", longPut.Y[i]-longPut.Y[i-1], -(longPut.X[i] - longPut.X[i-1]), 1e-9)
			checkedPut = true
			break
		}
	}
	if !checkedPut {
		t.Fatal("never walked the long put below the strike")
	}
}

func TestTimeAxisIsReallyTime(t *testing.T) {
	p := Params{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1}
	q, err := Build(p)
	if err != nil {
		t.Fatal(err)
	}
	var timeCall Curve
	for _, c := range q.SensitivityVolRateTime {
		if c.XLab == "Time to expiration" && c.Title == "Call option price" {
			timeCall = c
		}
	}
	if len(timeCall.Y) == 0 {
		t.Fatal("missing time curve")
	}
	lastX := timeCall.X[len(timeCall.X)-1]
	lastY := timeCall.Y[len(timeCall.Y)-1]
	almost(t, "last x", lastX, 2, 1e-12)
	almost(t, "price at T=2", lastY, Call(50, 50, 0.05, 0.2, 2), 1e-9)

	// The 2016 server passed the sweep in as volatility and held time at 1.
	buggy := Call(50, 50, 0.2, lastX, 1)
	if math.Abs(lastY-buggy) < 1e-6 {
		t.Fatal("time curve still uses the swapped 2016 arguments")
	}
}

func TestDeltaWings(t *testing.T) {
	q, err := Build(Params{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1})
	if err != nil {
		t.Fatal(err)
	}
	delta := q.GreeksI[0]
	if delta.Y[0] > 0.05 {
		t.Fatalf("deep out-of-the-money delta = %v", delta.Y[0])
	}
	if delta.Y[len(delta.Y)-1] < 0.95 {
		t.Fatalf("deep in-the-money delta = %v", delta.Y[len(delta.Y)-1])
	}
	gamma := q.GreeksI[2]
	_, mid := nearest(gamma, 50)
	if mid <= gamma.Y[len(gamma.Y)-1] {
		t.Fatal("gamma should peak near the strike, not in the wing")
	}
}

func nearest(c Curve, x float64) (float64, float64) {
	best := 0
	bestD := math.Abs(c.X[0] - x)
	for i := range c.X {
		if d := math.Abs(c.X[i] - x); d < bestD {
			best, bestD = i, d
		}
	}
	return c.X[best], c.Y[best]
}
