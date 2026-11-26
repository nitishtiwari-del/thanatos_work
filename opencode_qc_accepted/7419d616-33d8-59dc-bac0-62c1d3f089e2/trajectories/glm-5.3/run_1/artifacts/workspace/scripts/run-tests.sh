#!/usr/bin/env bash

# kod icerisinde herhangi bir dosya hata dondururse cık ve olusan hatayi döndur
set -e

# hangi dizinde olursak olalım uygulamamızın kök dizini üzerinden çalışması için
cd "${0%/*}/.."

echo "Running unit tests and flake 8 in the Docker container"
echo "............................."
docker compose run -T --rm app sh -c "pytest && flake8"
