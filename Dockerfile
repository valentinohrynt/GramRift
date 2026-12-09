FROM golang:1.23-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -o /gramrift ./cmd/gramrift
FROM debian:bookworm-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/* && useradd --uid 10001 --create-home gramrift
WORKDIR /app
COPY --from=build /gramrift /usr/local/bin/gramrift
RUN mkdir -p /app/data && chown -R gramrift:gramrift /app
USER gramrift
ENV GRAMRIFT_DATA=/app/data
ENTRYPOINT ["gramrift"]

# Optional remote browser; only reachable via host loopback and SSH tunnel.
FROM runtime AS browser
USER root
RUN apt-get update && apt-get install -y --no-install-recommends chromium xvfb xauth x11-utils x11vnc novnc websockify tini fonts-liberation && rm -rf /var/lib/apt/lists/*
COPY --chmod=755 deploy/remote-browser.sh /usr/local/bin/gramrift-remote
USER gramrift
ENV GRAMRIFT_REMOTE_BROWSER=true GRAMRIFT_CHROME=/usr/bin/chromium DISPLAY=:99
ENTRYPOINT ["/usr/bin/tini","-g","--","/usr/local/bin/gramrift-remote"]

# Default image remains the lightweight saved-session gateway.
FROM runtime AS gateway
