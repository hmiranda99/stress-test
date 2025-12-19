# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /app

# dependências 100% stdlib; sem go.sum necessário
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/stress-test ./cmd/stress-test

FROM alpine:3.20
WORKDIR /app
COPY --from=build /bin/stress-test /app/stress-test
ENTRYPOINT ["/app/stress-test"]
