# How observatory works

## One process

The JVM serves the page on port 8080:

| Path | What it does |
|---|---|
| `GET /` | The map page. |
| `GET /interaction2.html` | The Leaflet page, year slider, and legend. |
| `GET /static/leaflet/…` | Leaflet, served from this app. |
| `GET /target/…png` | Generated temperature and deviation tiles. |
| `GET /healthz` | `ok`. The probes of the chart and the Compose health check use it. |
| `GET /api/status` | One line of generation progress. |

On start the process binds the port, then reads the CSVs with Spark, interpolates a one-degree grid, and writes tiles for zoom 0 to 3. The browser draws those tiles on top of OpenStreetMap.

## Code

| Path | Role |
|---|---|
| `Main.scala` | HTTP server, generation, health check, and shutdown. |
| `Extraction.scala` | Spark session and the yearly averages. |
| `Visualization.scala` | Distance, inverse-distance weighting, and colour. |
| `Manipulation.scala` | Grid averages and deviations. |
| `Interaction.scala` | Tile geometry. |
| `Visualization2.scala` | Fast tiles from a finished grid. |
| `Interaction2.scala` | The two layers, colour scales, and year ranges. |

## Data

`OBSERVATORY_DATA` must point at a directory that contains `stations.csv` and one CSV per year from 1975 to 2015. Those files stay out of git and out of the image.

`Extraction.resolveDataFile` looks in `OBSERVATORY_DATA` first, then a few local dev paths. In Compose and Kubernetes the process sees the files at `/data`.

`OBSERVATORY_WORK` is where generated grids and tiles are written (`target/`). In Compose and the chart that path is usually a volume so a restart keeps finished tiles.

## Image

The build stage runs sbt and `stage`. The final image is a JRE with that staged program, the page, and Leaflet, running as user 65532. There is no curl, so the Compose health check runs `/app/bin/observatory -healthcheck`.

Spark 4.3.0 still ships some libraries inside shaded jars. `build.sbt` overrides the jars that sit on the classpath. `.trivyignore` lists the HIGH findings that remain inside those shaded copies.

The CSVs are not in the image. Mount them at `/data`.

## Chart

`deploy/kind/chart` is a Deployment, a Service, and two volume claims: one for the CSVs and one for the generated tiles. The pod runs as non-root. The probes call `/healthz`. The chart is generic Kubernetes; Kind, EKS, GKE, and other clusters use the same objects.

The CSVs must be on the data claim before generation can succeed. On Kind, `deploy/kind/install.sh` copies them from host `OBSERVATORY_DATA`. On other clusters you supply that step yourself.

## Tests

The suites cover antipodes, distance, colour interpolation, inverse-distance weighting, tile corners, bilinear interpolation, and Fahrenheit conversion. One Spark test reads the fixture `stations.csv` and `1975.csv`.
