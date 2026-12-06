# Task runner for Mod Updater (Wails v2 + React)

# Default to launching the app in development mode
default: dev

# Run the desktop app in live-reload dev mode
dev:
    wails dev

# Build and launch the production desktop app
run: build launch

# Launch the already-built desktop app
[macos]
launch:
    open build/bin/mod-updater.app

[linux]
launch:
    ./build/bin/mod-updater

[windows]
launch:
    build\bin\mod-updater.exe

# Build the production desktop application
build:
    wails build

# Install frontend npm dependencies
install:
    cd frontend && npm install

# Regenerate Wails JS/TS bindings from Go methods
bindings:
    wails generate module

# Build only the React frontend assets
frontend-build:
    cd frontend && npm run build

# Run Go unit tests
test:
    go test -count=1 -v ./...

# Run go vet static analysis
vet:
    go vet ./...

# Run tests, vet, and frontend production build
check: test vet frontend-build

# Remove generated build and frontend dist outputs
[unix]
clean:
    rm -rf build/bin frontend/dist

[windows]
clean:
    powershell -NoProfile -Command "Remove-Item -Recurse -Force -ErrorAction SilentlyContinue build/bin, frontend/dist"
