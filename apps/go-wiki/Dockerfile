# The build image is pinned by digest. When you update Go, change the tag and the digest together.
FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gowiki .

FROM scratch
COPY --from=build /gowiki /gowiki
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/gowiki"]