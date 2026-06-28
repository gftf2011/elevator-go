FROM redis:7-alpine

RUN apk add --no-cache gettext

COPY redis.conf.tpl /etc/redis/redis.conf.tpl
COPY users.acl.tpl /etc/redis/users.acl.tpl
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

ENTRYPOINT ["entrypoint.sh"]
