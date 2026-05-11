# orbot installation and build tool

BINARY=orbot
PREFIX=/usr/local/bin
SOURCE=./cmd/app

.PHONY: all build run install clean help

all: build

# compile the tool
build:
	@echo "building $(BINARY)..."
	@go build -o $(BINARY) $(SOURCE)

# run locally
run: build
	@./$(BINARY)

# system-wide installation
install: build
	@echo "installing $(BINARY) to $(PREFIX)"
	@sudo install -m 755 $(BINARY) $(PREFIX)/$(BINARY)
	@echo "done! you can now use '$(BINARY)' from anywhere"

# cleanup
clean:
	@rm -f $(BINARY)
	@echo "cleaned local binary"

# help for make commands
help:
	@echo "available commands:"
	@echo "  make build   - compile $(BINARY)"
	@echo "  make run     - build and execute locally"
	@echo "  make install - install to $(PREFIX) (requires sudo)"
	@echo "  make clean   - delete local binary"
