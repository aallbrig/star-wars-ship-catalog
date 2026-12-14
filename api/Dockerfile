# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=auto
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags='-s -w' -o /out/api ./cmd/api \
 && go build -trimpath -ldflags='-s -w' -o /out/ingest ./cmd/ingest \
 && mkdir -p /out/data

# One image, two commands: /api serves the catalog, /ingest fills it.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /out/ingest /
COPY --from=build --chown=nonroot:nonroot /out/data /data
COPY internal/swapi/testdata/starships.json /snapshot/starships.json
ENV API_ADDR=:8081 API_DB=/data/catalog.db INGEST_DB=/data/catalog.db \
    INGEST_SNAPSHOT=/snapshot/starships.json
EXPOSE 8081
USER nonroot:nonroot
HEALTHCHECK --interval=5s --timeout=3s --retries=10 CMD ["/api", "probe"]
ENTRYPOINT ["/api"]
