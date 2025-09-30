.PHONY: build-server

build-server:
	@echo "Building server..."
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o ./build/app main.go
	@echo "copy config to build..."
	@cp ./config/config.yaml ./build/config/config.yaml
	@echo "build server success"
