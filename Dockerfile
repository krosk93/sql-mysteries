# syntax=docker/dockerfile:1

# BusyBox musl és estàtic i inclou un servidor HTTP minimalista.
FROM busybox:1.36.1-musl AS busybox

# Imatge final des de zero: només el binari de BusyBox i els fitxers del joc.
FROM scratch

COPY --from=busybox /bin/busybox /bin/busybox

COPY index.html walkthrough.html /www/
COPY css/ /www/css/
COPY scripts/main.js scripts/codemirror.js scripts/codemirrorsql.js scripts/autorefresh.js scripts/worker.sql.js /www/scripts/
COPY 174092-clue-illustration.png schema.png /www/
COPY sql-murder-mystery.db /www/

USER 65534:65534
EXPOSE 8080

ENTRYPOINT ["/bin/busybox", "httpd", "-f", "-p", "8080", "-h", "/www"]
