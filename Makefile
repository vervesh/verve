AGENT_IMAGE = ghcr.io/vervesh/verve

# ── Build ────────────────────────────────────────────────────

.PHONY: build-tome
build-tome:
	go build -o bin/tome ./cmd/tome

# ── Agent Images ─────────────────────────────────────────────

.PHONY: build-agent
build-agent:
	docker build -f agent/Dockerfile -t verve:base .

.PHONY: build-agent-dev
build-agent-dev: build-agent
	docker build -f agent/Dockerfile.dev -t verve:dev .

.PHONY: push-agent
push-agent:
ifdef TAG
	docker buildx build --builder multiarch -f agent/Dockerfile --platform linux/amd64,linux/arm64 \
		-t $(AGENT_IMAGE):$(TAG) -t $(AGENT_IMAGE):base --push .
else
	docker buildx build --builder multiarch -f agent/Dockerfile --platform linux/amd64,linux/arm64 \
		-t $(AGENT_IMAGE):base --push .
endif

# ── Code Generation ──────────────────────────────────────────

.PHONY: generate
generate:
	go generate ./internal/sqlite/...

# ── UI ───────────────────────────────────────────────────────

.PHONY: ui-install
ui-install:
	cd ui && pnpm install

.PHONY: ui-dev
ui-dev:
	cd ui && pnpm dev

.PHONY: ui-build
ui-build:
	cd ui && pnpm build

.PHONY: ui-build-go
ui-build-go:
	cd ui && BUILD_PATH="../internal/frontend/dist" VITE_API_URL="" pnpm build
	git checkout -- internal/frontend/dist/placeholder.html

# ── Docker Compose ───────────────────────────────────────────

.PHONY: up
up: build-agent-dev
	docker compose up -d

.PHONY: up-build
up-build: build-agent-dev
	docker compose up -d --build

.PHONY: down
down:
	docker compose down

.PHONY: logs
logs:
	docker compose logs -f

# ── Release & Deploy ─────────────────────────────────────────

.PHONY: release
release:
	./scripts/release.sh $(BUMP)

.PHONY: deploy
deploy: ui-build-go
	fly deploy --config deploy/fly.toml --local-only

# ── Cleanup ──────────────────────────────────────────────────

.PHONY: clean
clean:
	rm -rf bin/
	rm -rf ui/dist/
	docker rmi verve:base 2>/dev/null || true
