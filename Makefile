.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1628-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1628 demo
grafico:
	./bin/ara1628 grafico assets/grafico.svg
serve:
	./bin/ara1628 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1628 grafico /tmp/ara1628-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1628-grafico-check.svg
	./bin/ara1628 demo > /dev/null
	./bin/ara1628 sessions exemplo/exemplo.json > /dev/null
clean:
	rm -f bin/.ara1628-bin
