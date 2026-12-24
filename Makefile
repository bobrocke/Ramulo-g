.PHONY: build run test vet tidy

build:
	go build -o Ramulo .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy
