.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara178-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara178 demo

grafico:
	./bin/ara178 grafico assets/grafico.svg

serve:
	./bin/ara178 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara178 grafico /tmp/ara178-grafico-check.svg
	diff assets/grafico.svg /tmp/ara178-grafico-check.svg
	./bin/ara178 demo > /dev/null
	./bin/ara178 avaliar exemplo/casa-exemplo.json > /dev/null
	./bin/ara178 diagnosticar torneira-pingando > /dev/null

clean:
	rm -f bin/.ara178-bin
