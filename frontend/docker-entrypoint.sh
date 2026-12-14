#!/bin/sh
# Entrypoint for frontend dev container.
# Anonymous Docker volumes (/app/node_modules, /app/.next) are created as root
# by default. Chown them to the `node` user so pnpm/Next.js can write as non-root.
chown -R node:node /app/node_modules /app/.next 2>/dev/null || true

# Drop privileges to the `node` user (UID 1000) and run the command.
exec su node -s /bin/sh -c "$*"
