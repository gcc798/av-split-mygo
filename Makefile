.PHONY: all darwin-arm64 darwin-amd64 windows-amd64

all: darwin-arm64 darwin-amd64 windows-amd64

darwin-arm64:
	go tool mygo build -platform darwin/arm64 -sign - -o dist

darwin-amd64:
	go tool mygo build -platform darwin/amd64 -sign - -o dist

windows-amd64:
	go tool mygo build -platform windows/amd64 -skip-installer -o dist
