#!/bin/sh
set -eu
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
CREATE USER orders WITH PASSWORD 'orders';
CREATE USER payments WITH PASSWORD 'payments';
CREATE DATABASE orders OWNER orders;
CREATE DATABASE payments OWNER payments;
SQL
PGPASSWORD=orders psql -v ON_ERROR_STOP=1 -U orders -d orders -f /migrations/orders/001_init.sql
PGPASSWORD=payments psql -v ON_ERROR_STOP=1 -U payments -d payments -f /migrations/payments/001_init.sql
