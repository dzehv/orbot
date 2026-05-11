.PHONY: build run clean

build:
	go build -o orbot ./cmd/app

run: build
	./orbot

clean:
	rm -f orbot

