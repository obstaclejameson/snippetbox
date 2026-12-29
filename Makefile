BINARY := /tmp/snippetbox

build:
	@go build -o ${BINARY} ./cmd/web

run: build
	@${BINARY}

watch:
	@air --build.cmd "go build -o ${BINARY} ./cmd/web" --build.entrypoint "${BINARY}"

clean:
	@rm -f ${BINARY}

.PHONY: build run watch clean