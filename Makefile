.PHONY: run test vet check build docker-build

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

check: test vet

build:
	go build -o bin/gorag .

docker-build:
	docker build -t missay-go-rag .
