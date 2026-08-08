.PHONY: proto build run-server run-client test docker-build docker-up clean

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/*.proto

build:
	go build -o bin/server.exe ./cmd/server
	go build -o bin/client.exe ./cmd/client

run-server:
	go run ./cmd/server

run-client:
	go run ./cmd/client

test:
	go test -v ./...

docker-build:
	docker build -t golang-grpc-unary .

docker-up:
	docker compose up --build

clean:
	rm -rf bin/
