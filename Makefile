APP := easybz
BIN := bin/$(APP)

.PHONY: build run test vet fmt clean

build:
	go build -trimpath -o $(BIN) ./cmd/easybz

run:
	go run ./cmd/easybz

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

clean:
	rm -rf bin
