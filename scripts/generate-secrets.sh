#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SECRETS_DIR="${ROOT_DIR}/secrets"
POSTGRES_GID=70
PROJECT_NAME="${COMPOSE_PROJECT_NAME:-hackademy}"
VOLUME_NAME="${PROJECT_NAME}_postgres_data"

umask 077

mkdir -p "$SECRETS_DIR"
chmod 700 "$SECRETS_DIR"

secrets=(
    "postgres_password"
    "todo_app_password"
)

# Prevent credential mismatches with an existing database
volumes=$(docker volume ls --format '{{.Name}}')

if grep -Fxq "$VOLUME_NAME" <<< "$volumes"; then
    for secret in "${secrets[@]}"; do
        if [[ ! -s "$SECRETS_DIR/$secret" ]]; then
            echo "Error: existing database volume with missing secret: $secret" >&2
            exit 1
        fi
    done
fi

for secret in "${secrets[@]}"; do

    file="$SECRETS_DIR/$secret"

    if [[ -L "$file" ]]; then
        echo "Error: symbolic links are not allowed: $secret" >&2
        exit 1
    fi

    if [[ -e "$file" ]]; then
        if [[ ! -f "$file" || ! -s "$file" ]]; then
            echo "Error: invalid secret file: $secret" >&2
            exit 1
        fi

        echo "[SKIP] $secret already exists"
    else
        openssl rand -hex 32 > "$file"
        echo "[OK] Generated $secret"
    fi

    if [[ "$(stat -c '%g' "$file")" != "$POSTGRES_GID" ]]; then
        sudo chgrp "$POSTGRES_GID" "$file"
    fi

    chmod 640 "$file"

done

echo "[OK] Secrets configuration completed"