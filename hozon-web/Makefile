.PHONY: build test vet fmt run clean

build:
	mkdir -p bin
	go build -o bin/hozon-server ./cmd/hozon-server

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

run: build
	./bin/hozon-server

clean:
	rm -rf bin data
