# optionplot

A Go web app for the Black–Scholes picture from the 2016 Shiny course project: European call and put prices on a stock that pays no dividends, the profit diagrams, the price sensitivities, and the Greeks.

It is the small counterpart of the Laravel app. One process serves the page and the API. There is no database, queue, or scheduler. How it is built: [ARCHITECTURE.md](ARCHITECTURE.md).

The 2016 Shiny source is [CourseProjectDDP](https://github.com/Tycho-1/CourseProjectDDP). The Go rewrite lived in the standalone [optionplot](https://github.com/Tycho-1/optionplot) repository before this monorepo became the only copy.

## Tests

Go runs in a container. The laptop needs Docker, not Go.

```bash
cd apps/optionplot
docker run --rm -v "$PWD:/src" -w /src golang:1.26 sh -c 'gofmt -l .; go vet ./... && go test -race ./...'
```

`gofmt -l .` should print nothing.

## Compose

```bash
docker compose up --build
# Browser: http://localhost:8081
curl -s http://localhost:8081/healthz
curl -s 'http://localhost:8081/api/quote?st=50&k=50&r=0.05&sigma=0.2&t=1'
```

Port 8081 keeps 8080 free for the Laravel app.

## Kind

`deploy/kind/install.sh` builds the image, tags it with `VERSION` plus part of the image ID, loads it into a Kind cluster, and installs the chart in `deploy/kind/chart` as release `optionplot` in namespace `optionplot`. The script talks to context `kind-<cluster>` and picks the cluster the same way as the Laravel app. The chart lives with the app until a shared chart for small web apps exists in [helm-charts](https://github.com/Tycho-1/helm-charts).

CI publishes the image to `ghcr.io/tycho-1/optionplot`: a commit tag for every change on `main`, and the version when you push the tag `optionplot/v<VERSION>`. The Kind script still builds locally.

```bash
kind create cluster
./deploy/kind/install.sh
# when more than one Kind cluster is running:
# KIND_CLUSTER=tiho-test ./deploy/kind/install.sh
kubectl --context kind-<cluster> -n optionplot port-forward svc/optionplot 8081:8080
kubectl --context kind-<cluster> -n optionplot get deploy,pod
helm --kube-context kind-<cluster> -n optionplot list
```

Then open http://127.0.0.1:8081 in the browser.

The sidebar uses the same inputs as the Shiny app. Spot 50, strike 50, interest rate 5%, volatility 20%, one year.

## What moved, and what changed

The formulas are the ones in the original `server.R`: price, delta, gamma, vega, rho, and theta, plus the long and short profit at expiry (payoff minus the premium).

Each plot still runs from just above zero to twice the input it is built around, so the current strike, spot, volatility, rate, or time sits in the middle of the axis.

One correction: in the original Sensitivity II tab, the time charts passed the time sweep into the volatility argument and left time fixed. Here, time is the variable on that axis.
