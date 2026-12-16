APP := qml.app
BIN := $(APP)/Contents/MacOS/qml
INSTALL_DIR := $(HOME)/Applications
AGENT := $(HOME)/Library/LaunchAgents/io.gaufran.qml.plist
DOMAIN := gui/$(shell id -u)

.PHONY: build test run install uninstall clean

build:
	mkdir -p $(APP)/Contents/MacOS
	cp Info.plist $(APP)/Contents/Info.plist
	go build -o $(BIN) .

test:
	go test ./...

run: build
	./$(BIN)

install: build
	mkdir -p $(INSTALL_DIR) $(dir $(AGENT))
	rm -rf $(INSTALL_DIR)/$(APP)
	cp -R $(APP) $(INSTALL_DIR)/
	sed "s|@BIN@|$(INSTALL_DIR)/$(BIN)|" io.gaufran.qml.plist > $(AGENT)
	launchctl bootout $(DOMAIN) $(AGENT) 2>/dev/null || true
	launchctl bootstrap $(DOMAIN) $(AGENT)

uninstall:
	launchctl bootout $(DOMAIN) $(AGENT) 2>/dev/null || true
	rm -f $(AGENT)
	rm -rf $(INSTALL_DIR)/$(APP)

clean:
	rm -rf $(APP)
