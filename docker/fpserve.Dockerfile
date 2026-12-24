# fpserve: the Go server of the site (cmd/fpserve). The templates and
# data/seuils.csv are copied into the image: the server renders pages with the
# SAME files as the static build. The static site (main pages, CSS, JS) is
# mounted at /site, layout.json at /export.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
# Code only: never "COPY . .". The repository holds enquete/ and docs/partage/
# (nominative data, never published) and raw/ (several GB).
COPY cmd/fpserve ./cmd/fpserve
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/fpserve ./cmd/fpserve

FROM alpine:3
RUN adduser -D -u 10001 fp
WORKDIR /app
COPY --from=build /out/fpserve /usr/local/bin/fpserve
COPY web/templates /app/web/templates
COPY data/seuils.csv /app/data/seuils.csv
USER fp
EXPOSE 8088
ENTRYPOINT ["/usr/local/bin/fpserve"]
