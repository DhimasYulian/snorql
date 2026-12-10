.PHONY: test lint fmt fuzz coverage clean site serve llms llms-check

test:
	go test -v -race ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	goimports -w .

fuzz:
	go test -run '^$$' -fuzz '^FuzzParseQueryString$$' -fuzztime 30s .
	go test -run '^$$' -fuzz '^FuzzParseJSONBody$$' -fuzztime 30s .

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

clean:
	rm -f coverage.out coverage.html

# Docs site (VitePress, in ./site). The playground engine is the real snorql
# library compiled to WebAssembly into site/public.
wasm:
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o site/public/snorql.wasm ./playground
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" site/public/

site: wasm
	cd site && bun install --frozen-lockfile && DOCS_BASE=/snorql/ bun run build

# Live-reloading dev server at http://localhost:5173/snorql/
serve: wasm
	cd site && bun install --frozen-lockfile && bun run dev

# LLM-facing docs: site/public/llms-full.txt is generated from the pages in ./site
# (llms.txt, the index, is hand-written). Run after editing any docs page.
llms:
	bun site/scripts/build-llms.mjs

llms-check:
	bun site/scripts/build-llms.mjs --check
