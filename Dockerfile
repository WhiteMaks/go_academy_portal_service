# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS builder

RUN apk add --no-cache ca-certificates git

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0

COPY sqlc.yaml ./
COPY .database ./.database
RUN sqlc generate

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/microservice ./cmd/microservice
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migration ./cmd/migration

FROM alpine:3.21 AS migration

RUN apk add --no-cache ca-certificates tzdata \
  && addgroup -S app \
  && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/migration ./migration
COPY config.json ./
COPY .database/migrations ./.database/migrations
COPY .database/functions ./.database/functions

RUN chmod +x ./migration \
  && chown -R app:app /app

USER app

ENTRYPOINT ["./migration"]

# Образ по умолчанию при `docker build` без --target
FROM alpine:3.21 AS microservice

RUN apk add --no-cache ca-certificates tzdata \
  && addgroup -S app \
  && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/microservice ./microservice
COPY config.json ./

RUN chmod +x ./microservice \
  && chown -R app:app /app

USER app

EXPOSE 8080

ENTRYPOINT ["./microservice"]