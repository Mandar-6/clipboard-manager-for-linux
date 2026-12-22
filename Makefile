.PHONY: build test extension integration benchmark clean service integration-service
build:
	mkdir -p build
	go build -o build/phase1-picker ./cmd/phase1-picker

test:
	go test ./...
	node --test tests/policy.test.js
	node --check extension/clipboard-manager-phase1@local/extension.js

extension:
	mkdir -p build
	gnome-extensions pack --force --out-dir=build --extra-source=policy.js extension/clipboard-manager-phase1@local

integration: build
	bash scripts/phase1-session.sh

benchmark: build
	python3 scripts/measure-picker.py

clean:
	rm -rf build

service:
	mkdir -p build
	go build -o build/clipboard-service ./cmd/clipboard-service

integration-service: service
	bash scripts/phase2-integration.sh
