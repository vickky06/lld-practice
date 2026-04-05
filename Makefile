APP_NAME := rate-limiter

.PHONY: build run test clean

build:
	go build -o $(APP_NAME) .

run:
	go run .

test:
	go test ./... -v

clean:
	rm -f $(APP_NAME)
