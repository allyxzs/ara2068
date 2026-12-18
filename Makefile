.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2068-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2068 demo
grafico:
	./bin/ara2068 grafico assets/grafico.svg
serve:
	./bin/ara2068 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2068 grafico /tmp/ara2068-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2068-grafico-check.svg
	./bin/ara2068 demo > /dev/null
	./bin/ara2068 assess exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara2068-bin
