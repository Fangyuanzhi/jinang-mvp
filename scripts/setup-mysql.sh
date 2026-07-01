#!/usr/bin/env bash
# One-shot local MySQL setup for 锦囊 MVP.
# - installs mysql-server (apt)
# - binds ONLY to 127.0.0.1
# - non-default SQL port 13306, X protocol port 13360
# - creates database `jinang` (utf8mb4)
# Requires sudo. Safe to re-run.
set -euo pipefail

PORT=13306
XPORT=13360
DB=jinang

echo "==> Installing mysql-server (apt)..."
sudo apt update
sudo apt install -y mysql-server

echo "==> Writing drop-in config (bind 127.0.0.1, port ${PORT})..."
sudo tee /etc/mysql/mysql.conf.d/zz-jinang.cnf >/dev/null <<EOF
[mysqld]
bind-address        = 127.0.0.1
port                = ${PORT}
mysqlx-bind-address = 127.0.0.1
mysqlx-port         = ${XPORT}
EOF

echo "==> Restarting mysql..."
sudo systemctl restart mysql
sleep 2

echo "==> Listening sockets (expect only 127.0.0.1):"
sudo ss -tlnp | grep -E ":${PORT}|:${XPORT}" || true

echo "==> Creating database \`${DB}\`..."
sudo mysql -e "CREATE DATABASE IF NOT EXISTS \`${DB}\` DEFAULT CHARSET utf8mb4;"
sudo mysql -e "SHOW DATABASES LIKE '${DB}';"

echo "==> Done. Verify backend/configs/config.yaml uses port ${PORT}, then run:"
echo "    cd backend && ./scripts/migrate.sh && ./scripts/run.sh"
