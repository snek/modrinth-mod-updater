.PHONY: build build-install test clean

BINARY := modrinth-mod-updater
INSTALL_DIR := ../bin

build:
	go build -o $(BINARY) .

build-install: build
	mkdir -p $(INSTALL_DIR)
	cp -f $(BINARY) $(INSTALL_DIR)/$(BINARY)
	chmod +x $(INSTALL_DIR)/$(BINARY)

test:
	go test ./...

clean:
	rm -f $(BINARY)
	rm -f $(INSTALL_DIR)/$(BINARY)
