run:
	-lsof -ti :8080 | xargs kill 2>/dev/null
	go run ./cmd/api

test:
	go vet ./... && go test -race ./...
