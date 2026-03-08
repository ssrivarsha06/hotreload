.PHONY: all build run demo test clean install

BINARY    := hotreload
BUILD_DIR := ./bin

build:
	@echo "==> Building hotreload..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/hotreload

install:
	@echo "==> Installing hotreload..."
	go install ./cmd/hotreload

demo: build
	@echo "==> Starting hotreload demo — edit testserver/cmd/server/main.go to see live reload!"
	$(BUILD_DIR)/$(BINARY) \
		--root  ./testserver \
		--build "go build -C ./testserver -o bin/server ./cmd/server" \
		--exec  "./testserver/bin/server"

test:
	go test ./... -v -race -timeout 30s

clean:
	rm -rf $(BUILD_DIR) ./testserver/bin

help:
	@echo "make build   — build hotreload binary"
	@echo "make demo    — run the live demo"
	@echo "make test    — run all tests"
	@echo "make install — install to GOPATH/bin"
	@echo "make clean   — remove build artifacts"
