.PHONY: build install test clean dev

build:
	mkdir -p bin
	install -m 755 gwt bin/gwt

install:
	mkdir -p $(HOME)/.local/bin
	install -m 755 gwt $(HOME)/.local/bin/gwt
	@echo "✓ Installed to $(HOME)/.local/bin/gwt"
	@echo "Make sure $(HOME)/.local/bin is in your PATH"

test:
	bash -n gwt

clean:
	rm -rf bin/

dev: build
	bash ./gwt
