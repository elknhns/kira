# API yang sama bisa jalan sebagai container (Fly.io / Railway) tanpa ubah kode.
# Build dari root repo (API memakai packages/engine lewat replace di go.mod):
#   docker build -f services/api/Dockerfile .
FROM golang:1.26 AS build
WORKDIR /src
COPY packages/engine ./packages/engine
COPY services/api/go.mod services/api/go.sum ./services/api/
WORKDIR /src/services/api
RUN go mod download
COPY services/api ./
RUN CGO_ENABLED=0 GOWORK=off go build -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12
COPY --from=build /api /api
ENV ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/api"]
