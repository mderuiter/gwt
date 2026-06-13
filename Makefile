.PHONY: build install test clean

build:
	go build -o bin/gwt .

install: build
	mkdir -p $(HOME)/bin
	cp bin/gwt $(HOME)/bin/gwt
	@echo "✓ Installed to $(HOME)/bin/gwt"
	@echo "Make sure $(HOME)/bin is in your PATH"

test:
	go test ./...

clean:
	rm -rf bin/
	go clean

dev: build
	./bin/gwt
