.PHONY: build install test vet clean

build:
	go build -o c2c .

install:
	go install .

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -f c2c
