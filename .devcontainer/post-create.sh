#!/usr/bin/env bash
set -euo pipefail

# Named volumes are created root-owned; hand them to the dev user.
sudo chown -R "$(id -u):$(id -g)" /go/pkg web/node_modules

go mod tidy          # downloads Go dependencies and writes go.sum
(cd web && npm install)
touch web/dist/.gitkeep

echo "Ready. Run: make dev"
