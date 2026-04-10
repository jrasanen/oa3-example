.PHONY: generate build run docs lint clean

generate:
	go generate ./...

build: generate
	go build -o example-server .

run: build
	./example-server

docs:
	npx @redocly/cli build-docs api.yml --output docs/index.html

lint:
	npx @redocly/cli lint api.yml

clean:
	rm -rf api/ docs/index.html example-server

