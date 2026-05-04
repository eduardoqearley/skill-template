BINARY     := SKL
VERSION    := $(shell cat VERSION)
LDFLAGS    := -ldflags "-X main.Version=$(VERSION)"
INSTALL_BIN := /usr/local/bin/$(BINARY)
MAN_DIR    := /usr/local/share/man/man1
SKILL_DIR  := $(HOME)/.claude/skills/$(BINARY)

.PHONY: build install install-skill clean release bump-patch bump-minor bump-major

build:
	go build $(LDFLAGS) -o dist/$(BINARY) ./cmd/$(BINARY)/

install: build
	install -m 755 dist/$(BINARY) $(INSTALL_BIN)
	mkdir -p $(MAN_DIR)
	cp man/$(BINARY).1 $(MAN_DIR)/
	mandb 2>/dev/null || true

install-skill:
	mkdir -p $(SKILL_DIR)
	cp SKILL.md $(SKILL_DIR)/SKILL.md

clean:
	rm -rf dist/

release: build
	@echo "Releasing v$(VERSION)"
	git add -A
	git commit -m "$(BINARY): rebuild dist v$(VERSION)"
	git tag v$(VERSION)

bump-patch:
	@echo $$(awk -F. '{print $$1"."$$2"."$$3+1}' VERSION) > VERSION
	@echo "Bumped to $$(cat VERSION)"

bump-minor:
	@echo $$(awk -F. '{print $$1"."$$2+1".0"}' VERSION) > VERSION
	@echo "Bumped to $$(cat VERSION)"

bump-major:
	@echo $$(awk -F. '{print $$1+1".0.0"}' VERSION) > VERSION
	@echo "Bumped to $$(cat VERSION)"
