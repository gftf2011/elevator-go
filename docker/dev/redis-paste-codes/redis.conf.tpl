bind 0.0.0.0
port ${REDIS_PORT}

requirepass ${REDIS_MASTER_PASSWORD}
aclfile /etc/redis/users.acl
protected-mode no

maxmemory ${REDIS_MAXMEMORY}
maxmemory-policy noeviction

save 3600 1
appendonly no

# List encoding
list-max-listpack-size -2

# Performance
hz ${REDIS_HZ}
io-threads ${REDIS_IO_THREADS}
io-threads-do-reads yes
activedefrag yes
lazyfree-lazy-server-del yes

# Connections
tcp-backlog 511
tcp-keepalive 60
timeout 0
