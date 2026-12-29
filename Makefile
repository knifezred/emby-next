.PHONY: build run test vet fmt docker clean

BIN := emby-next

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/$(BIN) ./cmd/emby-next

run: build
	./bin/$(BIN) serve

test:
	go test ./... -count=1

perf:
	EMBYNEXT_PERF=1 go test ./internal/emby -run TestBrowseSeventyThousandMovies -v -count=1 -timeout 600s

vet:
	go vet ./...

fmt:
	gofmt -w .

docker:
	docker compose build

clean:
	rm -rf bin
