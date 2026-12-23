.PHONY: build run vet tidy

build:
	go build -o Ramulo .

run:
	go run .

vet:
	go vet ./...

tidy:
	go mod tidy
