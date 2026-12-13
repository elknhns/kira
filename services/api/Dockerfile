# API yang sama bisa jalan sebagai container (Fly.io / Railway) tanpa ubah kode.
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM gcr.io/distroless/static-debian12
COPY --from=build /api /api
ENV ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/api"]
