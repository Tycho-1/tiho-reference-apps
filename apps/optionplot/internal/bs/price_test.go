package bs

import "math"
import "testing"

func TestCallPutKnownValues(t *testing.T) {
	// Default sidebar from ui.R, checked against an independent erf implementation.
	almost(t, "call", Call(50, 50, 0.05, 0.2, 1), 5.225291786092782, 1e-9)
	almost(t, "put", Put(50, 50, 0.05, 0.2, 1), 2.7867630111284853, 1e-9)

	// Hull's textbook case: S=49, K=50, r=0.05, σ=0.20, T=0.3846.
	almost(t, "hull call", Call(49, 50, 0.05, 0.2, 0.3846), 2.4004610869656666, 1e-9)
	almost(t, "hull put", Put(49, 50, 0.05, 0.2, 0.3846), 2.448146933950394, 1e-9)
}

func TestPutCallParity(t *testing.T) {
	cases := []Params{
		{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1},
		{Spot: 42, Strike: 40, Rate: 0.1, Sigma: 0.2, Time: 0.5},
		{Spot: 100, Strike: 90, Rate: 0, Sigma: 0.35, Time: 2},
		{Spot: 30, Strike: 50, Rate: 0.05, Sigma: 0, Time: 1},
		{Spot: 80, Strike: 50, Rate: 0.05, Sigma: 0, Time: 1},
		{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 0},
	}
	for _, p := range cases {
		call := Call(p.Spot, p.Strike, p.Rate, p.Sigma, p.Time)
		put := Put(p.Spot, p.Strike, p.Rate, p.Sigma, p.Time)
		left := call + p.Strike*math.Exp(-p.Rate*p.Time)
		right := put + p.Spot
		almost(t, "parity", left, right, 1e-9)
	}
}

func TestZeroVolLimits(t *testing.T) {
	// Certain to finish in the money for the call: price is S - K e^{-rT}.
	wantCall := 50 - 40*math.Exp(-0.05)
	almost(t, "zero vol call", Call(50, 40, 0.05, 0, 1), wantCall, 1e-12)
	almost(t, "zero vol put", Put(50, 40, 0.05, 0, 1), 0, 1e-12)
	almost(t, "delta call", DeltaCall(50, 40, 0.05, 0, 1), 1, 1e-12)
	// S is below the discounted strike, so the call delta is 0 and the put delta is -1.
	almost(t, "delta put itm", DeltaPut(40, 50, 0.05, 0, 1), -1, 1e-12)

	// At expiry the price is intrinsic.
	almost(t, "expiry call", Call(60, 50, 0.05, 0.2, 0), 10, 1e-12)
	almost(t, "expiry put", Put(60, 50, 0.05, 0.2, 0), 0, 1e-12)
	almost(t, "expiry delta", DeltaCall(40, 50, 0.05, 0.2, 0), 0, 1e-12)
}

func TestGreeksFiniteDifference(t *testing.T) {
	st, k, r, sigma, tme := 50.0, 50.0, 0.05, 0.2, 1.0
	h := 1e-4

	dS := (Call(st+h, k, r, sigma, tme) - Call(st-h, k, r, sigma, tme)) / (2 * h)
	almost(t, "delta call", dS, DeltaCall(st, k, r, sigma, tme), 1e-6)
	dSput := (Put(st+h, k, r, sigma, tme) - Put(st-h, k, r, sigma, tme)) / (2 * h)
	almost(t, "delta put", dSput, DeltaPut(st, k, r, sigma, tme), 1e-6)

	// Wider step: a second derivative cancels the leading digits of the price.
	hg := 1e-2
	gamma := (Call(st+hg, k, r, sigma, tme) - 2*Call(st, k, r, sigma, tme) + Call(st-hg, k, r, sigma, tme)) / (hg * hg)
	almost(t, "gamma", gamma, Gamma(st, k, r, sigma, tme), 1e-4)

	vega := (Call(st, k, r, sigma+h, tme) - Call(st, k, r, sigma-h, tme)) / (2 * h)
	almost(t, "vega", vega, Vega(st, k, r, sigma, tme), 1e-4)

	rho := (Call(st, k, r+h, sigma, tme) - Call(st, k, r-h, sigma, tme)) / (2 * h)
	almost(t, "rho call", rho, RhoCall(st, k, r, sigma, tme), 1e-4)
	rhoPut := (Put(st, k, r+h, sigma, tme) - Put(st, k, r-h, sigma, tme)) / (2 * h)
	almost(t, "rho put", rhoPut, RhoPut(st, k, r, sigma, tme), 1e-4)

	// Theta is the change as time passes, so time-to-expiry shrinks.
	theta := (Call(st, k, r, sigma, tme-h) - Call(st, k, r, sigma, tme+h)) / (2 * h)
	almost(t, "theta call", theta, ThetaCall(st, k, r, sigma, tme), 1e-4)
	thetaPut := (Put(st, k, r, sigma, tme-h) - Put(st, k, r, sigma, tme+h)) / (2 * h)
	almost(t, "theta put", thetaPut, ThetaPut(st, k, r, sigma, tme), 1e-4)
}

func TestValidate(t *testing.T) {
	ok := Params{Spot: 50, Strike: 50, Rate: 0.05, Sigma: 0.2, Time: 1}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := ok
	bad.Spot = 0
	if err := bad.Validate(); err == nil {
		t.Fatal("expected spot to be rejected")
	}
	bad = ok
	bad.Sigma = 1.2
	if err := bad.Validate(); err == nil {
		t.Fatal("expected volatility to be rejected")
	}
}

func almost(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %.12f want %.12f (tol %g)", name, got, want, tol)
	}
}
