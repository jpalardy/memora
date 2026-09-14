
VERSION = $(shell date +%Y%m%d)-$(shell git rev-parse --short HEAD)

.PHONY: build
build:
	make -C web optimize
	go build -ldflags "-X github.com/jpalardy/memora/cmd.VERSION=$(VERSION)" -o bin/memora

.PHONY: build-macos
build-macos:
	env GOOS=darwin GOARCH=arm64 $(MAKE) build

.PHONY: clean
clean:
	rm -rf bin/
	make -C web clean

.PHONY: purge
purge: clean
	make -C web purge

