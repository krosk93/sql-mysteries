# syntax=docker/dockerfile:1

# Precompressió dels assets amb BusyBox (gzip -9).
FROM busybox:1.36.1-musl AS assets
WORKDIR /www
COPY index.html walkthrough.html sql-murder-mystery.db ./
COPY css/ ./css/
COPY scripts/main.js scripts/codemirror.js scripts/codemirrorsql.js scripts/autorefresh.js scripts/worker.sql.js ./scripts/
RUN find . -type f \( -name '*.html' -o -name '*.css' -o -name '*.js' -o -name '*.db' \) \
    | while IFS= read -r f; do gzip -9 -c "$f" > "$f.gz" && rm "$f"; done
COPY 174092-clue-illustration.png schema.png ./

# Servidor HTTP estàtic en Go: concurrent, keep-alive, gzip i cache.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod server.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server .

FROM scratch
COPY --from=build /server /server
COPY --from=assets /www /www
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/server"]
