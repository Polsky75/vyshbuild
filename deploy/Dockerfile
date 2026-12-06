# syntax=docker/dockerfile:1

# Один образ на три сервиса: какую команду собирать, задаёт аргумент SERVICE.
FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download

COPY . .
ARG SERVICE=gateway
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/${SERVICE}

FROM alpine:3.20

RUN adduser -D -H -u 10001 app \
    && mkdir -p /data \
    && chown app:app /data
COPY --from=build /out/service /usr/local/bin/service

USER app
ENTRYPOINT ["/usr/local/bin/service"]
