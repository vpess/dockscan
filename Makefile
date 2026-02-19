build:
	@echo "Building binaries for Linux and Windows..."
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/dockscan main.go
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/dockscan.exe main.go
	@echo "Binaries built in /bin"

clean:
	rm -rf bin/