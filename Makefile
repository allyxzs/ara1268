.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1268-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1268 demo
grafico:
	./bin/ara1268 grafico assets/grafico.svg
serve:
	./bin/ara1268 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1268 grafico /tmp/ara1268-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1268-grafico-check.svg
	./bin/ara1268 demo > /dev/null
	./bin/ara1268 planejar exemplo/tarefas.json > /dev/null
clean:
	rm -f bin/.ara1268-bin
