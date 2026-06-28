[databases]
${DB_NAME} = host=postgres port=5432 dbname=${DB_NAME}

[pgbouncer]
listen_addr = 0.0.0.0
listen_port = 6432
auth_type = plain
auth_file = /tmp/userlist.txt

pool_mode = transaction
max_client_conn = 1000
default_pool_size = 80
min_pool_size = 10
reserve_pool_size = 10
reserve_pool_timeout = 3

ignore_startup_parameters = extra_float_digits
server_reset_query = DISCARD ALL

log_pooler_errors = 1
