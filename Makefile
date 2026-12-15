.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara513-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara513 demo

grafico:
	./bin/ara513 grafico assets/grafico.svg

serve:
	./bin/ara513 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara513 grafico /tmp/ara513-grafico-check.svg
	diff assets/grafico.svg /tmp/ara513-grafico-check.svg
	./bin/ara513 demo > /dev/null
	./bin/ara513 analisar exemplo/contratos.json > /dev/null

clean:
	rm -f bin/.ara513-bin
