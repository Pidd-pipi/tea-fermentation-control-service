.PHONY: build vet fmt test race run docker-build clean

BINARY := tea-fermentation-control-service

build:
	CGO_ENABLED=0 go build -trimpath -o bin/$(BINARY) .

vet:
	go vet ./...

fmt:
	gofmt -w .

test:
	go test ./...

race:
	go test -race ./...

run:
	go run .

docker-build:
	docker build -t tea-fermentation-control-service:latest .

linux-build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/$(BINARY)-linux-amd64 .

clean:
	rm -rf bin data
