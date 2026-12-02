GO ?= go
export CGO_ENABLED = 0

DATA ?= data

.PHONY: build test vet suite diff replay replay-full bench bench-full bars web serve \
	gen-xml-1g gen-xml-10g gen-messages clean

build:
	$(GO) build -o bin/ ./cmd/...

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

# The bars. Each runner prints pass/total and exits 0; see docs/TESTING.md.
suite:
	$(GO) run ./cmd/cdsuite

diff:
	$(GO) run ./cmd/cddiff

replay:
	$(GO) run ./cmd/cdreplay -data $(DATA)/replay

replay-full:
	$(GO) run ./cmd/cdreplay -full -data $(DATA)/replay

bench:
	$(GO) run ./cmd/cdbench -data $(DATA)/bench

bench-full:
	$(GO) run ./cmd/cdbench -full -data $(DATA)/bench

bars: suite diff replay bench

web:
	cd web && npx tsc -p .

serve: build web
	./bin/conduit serve -web web

gen-xml-1g:
	mkdir -p $(DATA) && $(GO) run ./cmd/cdgen xml -bytes 1073741824 -o $(DATA)/orders-1g.xml

gen-xml-10g:
	mkdir -p $(DATA) && $(GO) run ./cmd/cdgen xml -bytes 10737418240 -o $(DATA)/orders-10g.xml

gen-messages:
	mkdir -p $(DATA) && $(GO) run ./cmd/cdgen messages -n 10000000 -o $(DATA)/messages-10m.ndjson

clean:
	rm -rf bin web/dist
