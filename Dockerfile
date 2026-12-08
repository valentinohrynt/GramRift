FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -o /gramrift ./cmd/gramrift
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/* && useradd --uid 10001 --create-home gramrift
WORKDIR /app
COPY --from=build /gramrift /usr/local/bin/gramrift
RUN mkdir -p /app/data && chown -R gramrift:gramrift /app
USER gramrift
ENV GRAMRIFT_DATA=/app/data
ENTRYPOINT ["gramrift"]
