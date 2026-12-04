.PHONY: build run tunnel test tidy

BINARY := brocados-extensao

build:
	go build -o $(BINARY) .

run:
	go run .

tunnel:
	./scripts/rodar-com-ngrok.sh

test:
	go test ./... -race

tidy:
	go mod tidy
