.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1908-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1908 demo
grafico:
	./bin/ara1908 grafico assets/grafico.svg
serve:
	./bin/ara1908 serve
assets:
	python3 tools/make_assets.py
check: test
	true
	./bin/ara1908 grafico /tmp/ara1908-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1908-grafico-check.svg
	./bin/ara1908 demo > /dev/null
	./bin/ara1908 plan exemplo/pao.json > /dev/null
clean:
	rm -f bin/.ara1908-bin
