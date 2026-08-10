.PHONY: proto build run-server run-client run-client-docker run-client-wsl test test-unit test-integration docker-build docker-up docker-down docker-logs clean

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

run-client-docker:
	wsl bash -c "cd /mnt/d/PROJECTS/golang/projects/golang-grpc-unary && GRPC_CLIENT_ADDR=localhost:8888 go run ./cmd/client"

run-client-wsl:
	wsl bash -c "cd /mnt/d/PROJECTS/golang/projects/golang-grpc-unary && GRPC_CLIENT_ADDR=localhost:8888 go run ./cmd/client"

test:
	go test -v ./...

test-unit:
	go test -v ./internal/server/...

test-integration:
	go test -v -count=1 ./internal/repository/...

docker-build:
	docker build -t golang-grpc-unary .

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v

docker-logs:
	docker compose logs -f server

clean:
	rm -rf bin/
