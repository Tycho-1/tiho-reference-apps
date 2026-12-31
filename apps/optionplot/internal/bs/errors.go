package bs

import "errors"

var (
	errSpot      = errors.New("current price of the underlying must be greater than zero")
	errStrike    = errors.New("strike price must be greater than zero")
	errRate      = errors.New("interest rate must be between 0 and 1")
	errSigma     = errors.New("volatility must be between 0 and 1")
	errTime      = errors.New("time must be between 0 and 20 years")
	errNonFinite = errors.New("calculation produced a non-finite value")
)
