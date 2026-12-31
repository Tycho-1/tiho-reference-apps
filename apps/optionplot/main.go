package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"optionplot/internal/bs"
	"optionplot/internal/render"
)

//go:embed templates static
var content embed.FS

var pageRenderer *render.Renderer

func init() {
	var err error
	pageRenderer, err = render.New(content)
	if err != nil {
		panic(err)
	}
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	healthcheck := flag.Bool("healthcheck", false, "ask the server at addr for /healthz, then exit")
	flag.Parse()

	if *healthcheck {
		if err := checkHealth(*addr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           newMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Kubernetes stops a pod with SIGTERM. Finish the requests that are running, then exit.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Example Option Plot listening on http://localhost%s", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

// checkHealth asks the running server for /healthz. The image has no shell or curl,
// so the container health check in Compose runs the binary with -healthcheck.
func checkHealth(addr string) error {
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + addr + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned %d", resp.StatusCode)
	}
	return nil
}

func newMux() http.Handler {
	staticFS, err := fs.Sub(content, "static")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(staticFS))

	mux := http.NewServeMux()
	mux.Handle("GET /style.css", files)
	mux.Handle("GET /app.js", files)
	mux.HandleFunc("GET /api/quote", quoteHandler)
	mux.HandleFunc("POST /api/quote", quoteHandler)
	mux.HandleFunc("GET /{$}", indexHandler)
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// healthHandler answers the chart probes and checkHealth without rendering the page.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "ok")
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	err := pageRenderer.Index(w, render.IndexData{
		Page: render.Page{
			Title:  "Example Option Plot",
			Author: "Tihomir Nikolov",
		},
		Defaults: render.DefaultInputs(),
	})
	if err != nil {
		http.Error(w, "page unavailable", http.StatusInternalServerError)
	}
}

func quoteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params, err := readParams(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	quote, err := bs.Build(params)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(quote); err != nil {
		log.Printf("encode quote: %v", err)
	}
}

func readParams(r *http.Request) (bs.Params, error) {
	if r.Method == http.MethodGet {
		q := r.URL.Query()
		var p bs.Params
		var err error
		if p.Spot, err = requiredFloat(q.Get("st"), "st"); err != nil {
			return p, err
		}
		if p.Strike, err = requiredFloat(q.Get("k"), "k"); err != nil {
			return p, err
		}
		if p.Rate, err = requiredFloat(q.Get("r"), "r"); err != nil {
			return p, err
		}
		if p.Sigma, err = requiredFloat(q.Get("sigma"), "sigma"); err != nil {
			return p, err
		}
		if p.Time, err = requiredFloat(q.Get("t"), "t"); err != nil {
			return p, err
		}
		if err := p.Validate(); err != nil {
			return p, err
		}
		return p, nil
	}

	var p bs.Params
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return p, fmt.Errorf("send spot, strike, rate, volatility, and time as numbers")
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	return p, nil
}

func requiredFloat(raw, name string) (float64, error) {
	if raw == "" {
		return 0, fmt.Errorf("missing %s", name)
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", name)
	}
	return v, nil
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
