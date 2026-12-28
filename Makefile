.PHONY: build clean test fmt check

# build the binary for this machine as dist/termprobe
build:
	go build -o dist/termprobe .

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
