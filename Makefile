.PHONY: run test vet verify

run:
	go run ./cmd/api

test:
	go test -v ./...

vet:
	go vet ./...

verify: vet test
