#!/bin/sh
set -e

: "${REDIS_PORT:=6381}"
: "${REDIS_MASTER_PASSWORD:=masterpass}"
: "${REDIS_MAXMEMORY:=256mb}"
: "${REDIS_HZ:=100}"
: "${REDIS_IO_THREADS:=2}"
: "${REDIS_USERNAME:=pastescache}"
: "${REDIS_PASSWORD:=pastescache}"

export REDIS_PORT REDIS_MASTER_PASSWORD REDIS_MAXMEMORY REDIS_HZ REDIS_IO_THREADS REDIS_USERNAME REDIS_PASSWORD

envsubst < /etc/redis/redis.conf.tpl > /etc/redis/redis.conf
envsubst < /etc/redis/users.acl.tpl > /etc/redis/users.acl

exec redis-server /etc/redis/redis.conf
