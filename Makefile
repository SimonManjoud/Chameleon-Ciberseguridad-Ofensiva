.PHONY: build test race vet cross lab e2e clean

build:
	CGO_ENABLED=0 go build -o bin/chamaleon ./cmd/audit
	CGO_ENABLED=0 go build -o bin/labtarget ./cmd/labtarget

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

cross:
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o bin/chamaleon-linux-amd64   ./cmd/audit
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -o bin/chamaleon-linux-arm64   ./cmd/audit
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o bin/chamaleon-windows-amd64.exe ./cmd/audit
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -o bin/chamaleon-windows-arm64.exe ./cmd/audit

lab:
	go run ./cmd/labtarget

e2e:
	go test ./tests/e2e/...

clean:
	rm -rf bin reports reportes