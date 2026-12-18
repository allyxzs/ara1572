.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1572-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1572 demo
grafico:
	./bin/ara1572 grafico assets/grafico.svg
serve:
	./bin/ara1572 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1572 grafico /tmp/ara1572-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1572-grafico-check.svg
	./bin/ara1572 demo > /dev/null
	./bin/ara1572 guide exemplo/topics.json > /dev/null
clean:
	rm -f bin/.ara1572-bin
