.PHONY: test vet run fmt
run:
	go run ./cmd/ted
test:
	go test ./... -count=1
vet:
	go vet ./...
fmt:
	go fmt ./...
