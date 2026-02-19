APP_NAME = FocusBar
BUNDLE = $(APP_NAME).app
BINARY = focus-bar

all: $(BUNDLE)

$(BINARY): FocusBar.swift
	swiftc -O -o $(BINARY) FocusBar.swift -framework Cocoa

$(BUNDLE): $(BINARY) Info.plist
	mkdir -p $(BUNDLE)/Contents/MacOS
	cp $(BINARY) $(BUNDLE)/Contents/MacOS/$(BINARY)
	cp Info.plist $(BUNDLE)/Contents/

install: $(BUNDLE)
	cp -r $(BUNDLE) /Applications/
	@echo "Installed to /Applications/$(BUNDLE)"
	@echo "Run: open /Applications/$(BUNDLE)"

clean:
	rm -rf $(BINARY) $(BUNDLE)

.PHONY: all install clean
