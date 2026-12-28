.PHONY: build release clean test fmt check

# from the latest git tag, such as v0.1.0, or v0.1.0-3-g7abb3a9 for 3 commits after it
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# build the binary for this machine as dist/termprobe
build:
	go build -ldflags "-X main.version=$(VERSION)" -o dist/termprobe .

# build the archives for all platforms in dist/release
release:
	scripts/release.sh "$(VERSION)"

clean:
	rm -rf dist

test:
	go test -race ./...

fmt:
	gofmt -w .

# everything that should pass before submitting a change
check:
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then \
		echo "Not formatted, run 'make fmt':"; echo "$$files"; exit 1; \
	fi
	go vet ./...
	$(MAKE) test
