.DEFAULT_GOAL := all

TGT="aoc-2026"

GO=$(shell which go)
DISTVER=$(shell git describe --always --dirty --long --tags)
PKG=$(shell head -1 go.mod | sed 's/^module //')

export CGO_ENABLED=0

all: dist

test:
	$(GO) vet ./...
	staticcheck ./...
	$(GO) test -v ./...

dist: clean
	$(GO) build -trimpath -ldflags "-X $(PKG)/internal/config.Version=$(DISTVER) -X $(PKG)/internal/config.SourceUrl=$(PKG) -X $(PKG)/internal/config.Me=$(TGT)" -o $(TGT)

race: export CGO_ENABLED=1
race:
	$(GO) run --trimpath -ldflags "-X $(PKG)/internal/config.Version=$(DISTVER) -X $(PKG)/internal/config.SourceUrl=$(PKG) -X $(PKG)/internal/config.Me=$(TGT)" --race . 

dev: 
	@gow -c -s -e=go,mod,yaml run -trimpath -ldflags "-X $(PKG)/internal/config.Version=$(DISTVER) -X $(PKG)/internal/config.SourceUrl=$(PKG) -X $(PKG)/internal/config.Me=$(TGT)" . day03 -i input_data/day03.2.txt

upgrade:
	$(GO) get -u && $(GO) mod tidy

clean:
	$(RM) $(TGT)

goformat:
	gofmt -s -w .
