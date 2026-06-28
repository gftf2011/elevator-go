FROM alpine:3.20

RUN apk add --no-cache pgbouncer gettext postgresql-client && \
    adduser -D -H pgbouncer && \
    mkdir -p /etc/pgbouncer && \
    chown pgbouncer:pgbouncer /etc/pgbouncer

COPY pgbouncer.ini.tpl /etc/pgbouncer/pgbouncer.ini.tpl
COPY userlist.txt.tpl  /etc/pgbouncer/userlist.txt.tpl
COPY entrypoint.sh     /entrypoint.sh

RUN chmod +x /entrypoint.sh

USER pgbouncer

ENTRYPOINT ["/entrypoint.sh"]
