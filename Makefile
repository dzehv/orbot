.PHONY: build run clean

build:
	go build -o orbot main.go

run: build
	./orbot

clean:
	rm -f orbot
