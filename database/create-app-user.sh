#!/usr/bin/env bash

set -euo pipefail

PASSWORD_FILE="/run/secrets/todo_app_password"

if [[ ! -s "$PASSWORD_FILE" || ! -r "$PASSWORD_FILE" ]]; then
    echo "Error: application password file missing or unreadable" >&2
    exit 1
fi

APP_PASSWORD=$(< "$PASSWORD_FILE")

if [[ ! "$APP_PASSWORD" =~ ^[a-f0-9]{64}$ ]]; then
    echo "Error: invalid application password format" >&2
    exit 1
fi

printf '%s\n%s\n' "$APP_PASSWORD" "$APP_PASSWORD" |
    psql -X \
        --username "$POSTGRES_USER" \
        --dbname "$POSTGRES_DB" \
        --set ON_ERROR_STOP=1 \
        --single-transaction \
        -c "CREATE ROLE todo_app LOGIN;" \
        -c '\password todo_app' \
        -c "GRANT CONNECT ON DATABASE todo TO todo_app;" \
        -c "GRANT USAGE ON SCHEMA public TO todo_app;" \
        -c "GRANT SELECT, DELETE ON TABLE public.tasks TO todo_app;" \
        -c "GRANT INSERT (title) ON TABLE public.tasks TO todo_app;" \
        -c "GRANT UPDATE (completed) ON TABLE public.tasks TO todo_app;"

unset APP_PASSWORD

echo "Application user created successfully"