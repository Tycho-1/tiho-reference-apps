package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQuotePostDefault(t *testing.T) {
	body := `{"st":50,"k":50,"r":0.05,"sigma":0.2,"t":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/quote", strings.NewReader(body))
	rr := httptest.NewRecorder()
	quoteHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
	var got struct {
		Call         float64 `json:"call"`
		Put          float64 `json:"put"`
		CallPlusK    float64 `json:"callPlusK"`
		PutPlusStock float64 `json:"putPlusStock"`
		Profit       []struct {
			X []float64 `json:"x"`
			Y []float64 `json:"y"`
		} `json:"profit"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if mathAbs(got.Call-5.225291786092782) > 1e-9 {
		t.Fatalf("call %v", got.Call)
	}
	if mathAbs(got.CallPlusK-got.PutPlusStock) > 1e-9 {
		t.Fatalf("parity %v vs %v", got.CallPlusK, got.PutPlusStock)
	}
	if len(got.Profit) != 4 || len(got.Profit[0].X) < 50 {
		t.Fatalf("profit series missing: %d", len(got.Profit))
	}
}

func TestQuoteRejectsBadSpot(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/quote", strings.NewReader(`{"st":0,"k":50,"r":0.05,"sigma":0.2,"t":1}`))
	rr := httptest.NewRecorder()
	quoteHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status %d", rr.Code)
	}
}

func TestQuoteGet(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/quote?st=50&k=50&r=0.05&sigma=0.2&t=1", nil)
	rr := httptest.NewRecorder()
	quoteHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
}

func TestIndex(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	indexHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{
		"Example Option Plot",
		`class="side"`,
		`href="/style.css"`,
		`src="/app.js"`,
		`value="50"`,
		"Tihomir Nikolov",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	if strings.Contains(body, "tycho-1.github.io") || strings.Contains(body, ">Tiho<") {
		t.Fatal("page still uses the portfolio chrome")
	}
}

func TestStaticStyle(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/style.css", nil)
	rr := httptest.NewRecorder()
	newMux().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "--side:") {
		t.Fatal("app stylesheet was not served")
	}
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	newMux().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || strings.TrimSpace(rr.Body.String()) != "ok" {
		t.Fatalf("status %d body %q", rr.Code, rr.Body.String())
	}
}
