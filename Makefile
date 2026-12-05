BIN     := note
DESTDIR := /usr/local/bin

VESTABOARD_DIR ?= $(CURDIR)
NOTE_BIN       ?= $(VESTABOARD_DIR)/$(BIN)
VERSION        := $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)

STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0

SERVICE := $(HOME)/.config/systemd/user/vestaboard.service

.PHONY: build install uninstall tidy lint vuln test check config-init \
        cron cron-init cron-update cron-uninstall daemon daemon-uninstall

# ── Build ─────────────────────────────────────────────────────────────────────

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BIN) ./cmd/note

install: build
	install -m 755 $(BIN) $(DESTDIR)/$(BIN)
	@echo "Installed $(DESTDIR)/$(BIN). For shell completion add one of:"
	@echo "  note completion bash >> ~/.bash_profile"
	@echo "  note completion zsh  >> ~/.zshrc"
	@echo "  note completion fish >  ~/.config/fish/completions/note.fish"

uninstall:
	rm -f $(DESTDIR)/$(BIN)

# run-<command> builds and runs one command, e.g. make run-weather.
run-%: build
	./$(BIN) $*

# ── Quality ───────────────────────────────────────────────────────────────────

tidy:
	go mod tidy

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	go run $(STATICCHECK) ./...

vuln:
	go run $(GOVULNCHECK) ./...

test:
	go test -race ./...

# check runs everything CI runs.
check: lint vuln test
	go mod tidy -diff

# ── Config ────────────────────────────────────────────────────────────────────

# The config holds API tokens and private calendar URLs, so only its owner
# may read it.
config-init:
	@test ! -e config.yaml || (echo "config.yaml already exists; remove it first." && exit 1)
	install -m 600 config.yaml.example config.yaml
	@echo "Created config.yaml; edit it to add your token and location."

# ── Cron ──────────────────────────────────────────────────────────────────────
# Entries live between BEGIN/END VESTABOARD markers in the user crontab; the
# rest of the crontab is left alone. The template is rendered straight into a
# pipe, never a shared temporary file another user could tamper with.

CRON_MARKER     := \# BEGIN VESTABOARD
CRON_STRIP      := crontab -l 2>/dev/null | awk '/^\# BEGIN VESTABOARD/{skip=1} !skip{print} /^\# END VESTABOARD/{skip=0}'
CRON_RENDER     := sed -e 's|{{VESTABOARD_DIR}}|$(VESTABOARD_DIR)|g' \
                       -e 's|{{VESTABOARD_LOG}}|$(VESTABOARD_DIR)/vestaboard.log|g' \
                       -e 's|{{NOTE_BIN}}|$(NOTE_BIN)|g' crontab.template
CRON_INSTALLED  := crontab -l 2>/dev/null | grep -q '^$(CRON_MARKER)'

# cron installs the schedule, replacing any earlier copy.
cron:
	@{ $(CRON_STRIP); echo '$(CRON_MARKER)'; $(CRON_RENDER); echo '\# END VESTABOARD'; } | crontab -
	@echo "Installed the vestaboard schedule in your crontab."

# cron-init installs only if no schedule is installed yet.
cron-init:
	@! $(CRON_INSTALLED) || (echo "Already installed; use make cron to replace it." && exit 1)
	@$(MAKE) --no-print-directory cron

cron-update: cron

cron-uninstall:
	@$(CRON_STRIP) | crontab -
	@echo "Removed the vestaboard schedule from your crontab."

# ── Daemon (systemd user service) ─────────────────────────────────────────────

define UNIT
[Unit]
Description=Vestaboard Note Daemon
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
WorkingDirectory=$(VESTABOARD_DIR)
ExecStart=$(NOTE_BIN) daemon
Restart=on-failure
RestartSec=10
NoNewPrivileges=yes

[Install]
WantedBy=default.target
endef
export UNIT

daemon: build
	@mkdir -p $(dir $(SERVICE))
	@echo "$$UNIT" > $(SERVICE)
	loginctl enable-linger $(USER)
	systemctl --user daemon-reload
	systemctl --user enable --now vestaboard
	@echo "Daemon running. Status: systemctl --user status vestaboard"
	@echo "Logs: journalctl --user -u vestaboard -f"

daemon-uninstall:
	-systemctl --user disable --now vestaboard
	rm -f $(SERVICE)
	systemctl --user daemon-reload
