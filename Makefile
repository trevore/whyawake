APP=WhyAwake
EXE=whyawake
VERSION=v0.12
REPO=trevore/whyawake

# "-" signs ad hoc. Notarizing needs a Developer ID Application identity.
IDENTITY ?= -
INSTALL_DIR ?= /Applications

SDK=$(shell xcrun --sdk macosx --show-sdk-path)
BUILD=build
APPDIR=$(BUILD)/$(APP).app

# Go 1.27 requires macOS 13
MACOS_MIN=13.0

GO=go
GOFLAGS=-trimpath -ldflags="-s -w -X main.version=$(VERSION) -X main.adHoc=$(ADHOC)"

ifeq ($(IDENTITY),-)
SIGNFLAGS=
ADHOC=yes
else
SIGNFLAGS=--timestamp
ADHOC=no
endif

.PHONY: all amd64 arm64 universal app sign install notarize zip release test clean web-preview

all: sign

$(BUILD):
	mkdir -p $(BUILD)

# Capture a JSON snapshot of the running menu for the menuet.app showcase.
# Override MENUET_SNAPSHOT_DELAY to give startup goroutines more time to
# populate state (default is 2s).
web-preview: $(BUILD)
	$(GO) build $(GOFLAGS) -o $(BUILD)/$(EXE)-snapshot .
	MENUET_SNAPSHOT_PATH=menuet-demo.json $(BUILD)/$(EXE)-snapshot
	@echo "Wrote menuet-demo.json"

amd64 arm64: $(BUILD)
	CGO_ENABLED=1 GOOS=darwin GOARCH=$@ \
	  CGO_CFLAGS="-mmacosx-version-min=$(MACOS_MIN) -isysroot $(SDK)" \
	  CGO_LDFLAGS="-mmacosx-version-min=$(MACOS_MIN)" \
	  $(GO) build $(GOFLAGS) -o $(BUILD)/$(EXE)-$@ .

universal: amd64 arm64
	lipo -create -output $(BUILD)/$(EXE) $(BUILD)/$(EXE)-amd64 $(BUILD)/$(EXE)-arm64
	lipo -info $(BUILD)/$(EXE)

app: universal
	rm -rf $(APPDIR)
	cp -R bundle $(APPDIR)
	mkdir -p $(APPDIR)/Contents/MacOS
	cp $(BUILD)/$(EXE) $(APPDIR)/Contents/MacOS/$(EXE)
	plutil -replace CFBundleShortVersionString -string $(VERSION:v%=%) $(APPDIR)/Contents/Info.plist
	plutil -replace CFBundleVersion -string $(VERSION:v%=%) $(APPDIR)/Contents/Info.plist

sign: app
	codesign --force --options runtime $(SIGNFLAGS) \
	  --sign "$(IDENTITY)" $(APPDIR)
	codesign --verify --deep --strict $(APPDIR)

# Quit the running app first; this does not do it for you.
install: sign
	rm -rf "$(INSTALL_DIR)/$(APP).app"
	ditto $(APPDIR) "$(INSTALL_DIR)/$(APP).app"

test:
	$(GO) vet ./...
	$(GO) test -race ./...

zip: sign
	rm -f $(BUILD)/$(APP).app.zip
	ditto -c -k --keepParent $(APPDIR) $(BUILD)/$(APP).app.zip

# Needs a real IDENTITY and a keychain profile named AC_NOTARY:
# xcrun notarytool store-credentials AC_NOTARY
notarize: zip
	xcrun notarytool submit $(BUILD)/$(APP).app.zip --keychain-profile AC_NOTARY --wait
	xcrun stapler staple $(APPDIR)
	rm -f $(BUILD)/$(APP).app.zip
	ditto -c -k --keepParent $(APPDIR) $(BUILD)/$(APP).app.zip

# Publishes whatever zip is in $(BUILD): run "make zip" or "make notarize" first.
release:
	gh release create $(VERSION) $(BUILD)/$(APP).app.zip \
	  --repo $(REPO) \
	  --title "$(VERSION)" \
	  --notes-file RELEASE_NOTES.md

clean:
	rm -rf $(BUILD)
