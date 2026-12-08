.PHONY: build test check

build:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist/scrcpy-gui.exe ./cmd/layar

test:
	go test -race ./...

check:
	go vet ./...
	GOOS=windows GOARCH=amd64 go vet ./...
