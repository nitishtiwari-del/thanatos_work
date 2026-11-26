# SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
# SPDX-License-Identifier: MIT

include .env

.PHONY: clean test setup merge tag reset-db upgrade-deps upgrade-deps-pre podman-stop build-all-arches
.PHONY: build podman-build podman-run podman-test
.PHONY: build-release podman-build-release podman-run-release podman-test-release
.PHONY: minify deploy purge-cache publish

setup:
	podman buildx inspect --bootstrap

merge:
	git switch main
	git merge dev
	git switch dev

short_sha := $(shell git rev-parse --short HEAD)
build:
	cd backend && go build -ldflags "-X chhoto-url/internal/config.GitCommit=${short_sha}" -o ../chhoto-url .
build-release:
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o ../chhoto-url .
test:
	cd backend && go vet ./... && go test ./...

# The container images that only copy a binary need one per architecture.
arches := amd64/amd64 arm64/arm64 arm/armv7 riscv64/riscv64
build-all-arches:
	@for pair in ${arches}; do \
		goarch=$${pair%/*}; dir=$${pair#*/}; \
		echo "Building $$dir"; \
		(cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$$goarch \
			go build -trimpath -ldflags "-s -w" -o bin/$$dir/chhoto-url .) || exit 1; \
	done

podman-clean:
	podman image prune -f
podman-build: build
	podman build --tag chhoto-url:debug -f deploy/Containerfile.debug .
podman-build-release: build-release build-all-arches
	podman build --tag chhoto-url:release --build-arg TARGETARCH=amd64 -f deploy/Containerfile.alpine .

podman-stop:
	podman ps -q --filter "name=chhoto-url" | xargs -r podman stop
	podman ps -aq --filter "name=chhoto-url" | xargs -r podman rm

podman-run: podman-stop
	podman run -t -p ${CHHOTO_LISTEN_PORT}:${CHHOTO_LISTEN_PORT} --name chhoto-url \
		--env-file ./.env -v "${DB_DIR}:/data" -v "./frontend:/frontend" -d chhoto-url:debug
	podman logs chhoto-url -f 
podman-run-release: podman-stop
	podman run -t -p ${CHHOTO_LISTEN_PORT}:${CHHOTO_LISTEN_PORT} --name chhoto-url \
		--env-file ./.env -v "${DB_DIR}:/data" -d chhoto-url:release
	podman logs chhoto-url -f 

reset-db: podman-stop
	rm -f testing-data/urls.sqlite-shm testing-data/urls.sqlite-wal
	cp testing-data/urls1.sqlite testing-data/urls.sqlite
podman-test: test podman-build podman-clean podman-run
podman-test-release: test podman-build-release podman-clean podman-run-release

upgrade-deps-pre:
	cd backend && go get -u ./... && go mod tidy
	git add backend/go.mod backend/go.sum
	git commit -m "chore: Updated deps"
upgrade-deps: upgrade-deps-pre test

conf_tag := $(shell sed -rn 's/^const Version = "(.+)"$$/\1/p' backend/internal/config/config.go)
last_tag := $(shell git tag -l | tail -1)
bumped := $(shell git log -1 --pretty=%B | grep "build: Bumped version to " | wc -l)
uncommitted := $(shell git status --porcelain=v1 2>/dev/null | wc -l)
upgrade-version:
	@echo "Bump backend/internal/config/config.go Version and run 'make tag'"

tag:
ifeq (${bumped}, 1)
ifneq (${uncommitted}, 0)
	false;
endif
ifneq (${conf_tag}, ${last_tag})
	git tag ${conf_tag} -m "Version ${conf_tag}"
endif
else
	false;
endif

clean: podman-stop
	@echo "Cleaning up..."
	rm -f chhoto-url
	cd backend && go clean

minify:
	rm -rf "./minified-tmp/"
	@echo "Minifying resources..."
	minify -rs "./site/" -o "./minified-tmp/"
	find ./minified-tmp/ -type f -regextype egrep -not -regex '.+\.(html|js|css|svg|ico|png|webp)' -delete

deploy: minify
	@echo "Deploying website for public access..."
	rsync -aAXhP --delete "./minified-tmp/" "vps-rsync:/home/admin/podman/chhoto-url/landing/"

purge-cache:
	@set -e; \
	token="$$(cat "$$HOME/.config/cloudflare_cache_purge_token")"; \
	zone_id="$$(curl -fsS \
		"https://api.cloudflare.com/client/v4/zones?name=chhoto.link" \
		-H "Authorization: Bearer $$token" \
		| jq -r '.result[0].id')"; \
	if [ -z "$$zone_id" ] || [ "$$zone_id" = "null" ]; then \
		echo "Failed to find Cloudflare zone for chhoto.link" >&2; \
		exit 1; \
	fi; \
	response="$$(curl -fsS \
		-X POST \
		"https://api.cloudflare.com/client/v4/zones/$$zone_id/purge_cache" \
		-H "Authorization: Bearer $$token" \
		-H "Content-Type: application/json" \
		--data '{"hosts":["chhoto.link"]}')"; \
	if ! printf '%s\n' "$$response" | jq -e '.success == true' >/dev/null; then \
		echo "Cloudflare cache purge failed:" >&2; \
		printf '%s\n' "$$response" | jq . >&2; \
		exit 1; \
	fi; \
	echo "Cloudflare cache purged for chhoto.link"

publish: deploy purge-cache
	rm -rf "./minified-tmp/"
	@echo "Done!"

