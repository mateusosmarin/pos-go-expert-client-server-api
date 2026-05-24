.PHONY: build server client

build:
	@go build -o ./server ./cmd/server/server.go
	@go build -o ./client ./cmd/client/client.go

server:
	@go run ./cmd/server/server.go

client:
	@go run ./cmd/client/client.go
