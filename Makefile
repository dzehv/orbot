.PHONY: build run clean

build:
	go build -o orbot ./cmd/orbot

run: build
	./orbot

clean:
	rm -f orbot

