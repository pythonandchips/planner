.PHONY: check fmt vet lint test
check: fmt vet lint test
fmt:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
vet:
	go vet ./...
lint:
	go tool golangci-lint run
test:
	go test ./...
