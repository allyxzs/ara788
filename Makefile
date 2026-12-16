.PHONY: build test demo analisar serve grafico assets check clean
build:
	go build -o bin/.ara788-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara788 demo
analisar:
	./bin/ara788 analisar exemplo/analise.json
serve:
	./bin/ara788 serve
grafico:
	./bin/ara788 grafico assets/grafico.svg
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara788 grafico /tmp/grafico-788.svg
	diff assets/grafico.svg /tmp/grafico-788.svg
	./bin/ara788 demo > /dev/null
	./bin/ara788 analisar exemplo/analise.json > /dev/null
clean:
	rm -f bin/.ara788-bin
