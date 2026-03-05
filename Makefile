.PHONY: build test install clean

build:
	go build -o oops ./cmd/oops

test:
	go test ./...

install:
	go install ./cmd/oops

clean:
	rm -f oops
