.PHONY: build test extension integration benchmark clean service integration-service extension-prod integration-capture integration-capture-outage picker integration-picker install update uninstall install-status integration-install measure-phase5
build:
	mkdir -p build
	go build -o build/phase1-picker ./cmd/phase1-picker

test:
	go test ./...
	node --test tests/policy.test.js
	node --check extension/clipboard-manager-phase1@local/extension.js
	node --check extension/clipboard-manager@local/extension.js
	node --check tests/phase3-session.js
	node --check tests/phase3-x11.js
	node --check tests/phase3-outage.js
	node --check tests/phase4-session.js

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

extension-prod:
	mkdir -p build
	gnome-extensions pack --force --out-dir=build --extra-source=policy.js extension/clipboard-manager@local

integration-capture: service
	bash scripts/phase3-session.sh

integration-capture-outage: service
	PHASE3_OUTAGE=1 bash scripts/phase3-session.sh

picker:
	mkdir -p build
	go build -o build/clipboard-picker ./cmd/clipboard-picker

integration-picker: service picker
	bash scripts/phase4-session.sh

install:
	python3 scripts/manage-install.py install

update:
	python3 scripts/manage-install.py update

uninstall:
	python3 scripts/manage-install.py uninstall

install-status:
	python3 scripts/manage-install.py status

integration-install:
	bash scripts/phase5-install.sh

measure-phase5:
	bash scripts/measure-phase5.sh
