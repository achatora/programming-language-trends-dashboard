FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/importer ./cmd/importer

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/api /usr/local/bin/api
COPY --from=builder /bin/importer /usr/local/bin/importer
COPY migrations ./migrations

EXPOSE 8080

CMD ["api"]

