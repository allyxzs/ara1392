.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1392-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1392 demo
grafico:
	./bin/ara1392 grafico assets/grafico.svg
serve:
	./bin/ara1392 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1392 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	rm -f .grafico-check.svg
	./bin/ara1392 demo > /dev/null
	./bin/ara1392 archive exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1392-bin .grafico-check.svg
