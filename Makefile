.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara201-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara201 demo

grafico:
	./bin/ara201 grafico assets/grafico.svg

serve:
	./bin/ara201 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara201 grafico /tmp/ara201-grafico-check.svg
	diff assets/grafico.svg /tmp/ara201-grafico-check.svg
	./bin/ara201 demo > /dev/null
	./bin/ara201 analisar exemplo/mensagem.json > /dev/null

clean:
	rm -f bin/.ara201-bin
