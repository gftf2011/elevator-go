#!/bin/sh
set -e

DB_NAME=${DB_NAME:-pastebin}
DB_USER=${DB_USER:-pastebin}
DB_PASSWORD=${DB_PASSWORD:-pastebin}

export DB_NAME DB_USER DB_PASSWORD

envsubst < /etc/pgbouncer/pgbouncer.ini.tpl > /tmp/pgbouncer.ini
envsubst < /etc/pgbouncer/userlist.txt.tpl  > /tmp/userlist.txt

exec pgbouncer /tmp/pgbouncer.ini
