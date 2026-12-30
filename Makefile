# Aliases for Linux habits. tools/task is the one definition of each check, and it also runs on
# Windows: go run ./tools/task <command>.
TASK := go run ./tools/task

.PHONY: check check-fast setup dev fmt fmt-check vet lint test vuln web web-check guard watcher-test build docker clean

check check-fast setup dev fmt fmt-check vet lint test vuln web web-check guard watcher-test build:
	$(TASK) $@

VERSION ?= r$(shell git rev-list --count HEAD).$(shell git rev-parse --short HEAD)

docker:
	docker build --build-arg VERSION=$(VERSION) -t logbook:dev .

clean:
	rm -rf bin web/build
	find internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
