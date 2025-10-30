.DEFAULT_GOAL := build

.PHONY: build clean 
.PHONY: go_test_unit go_test_bench 

SERVICE = domain-counter
GOPROXY=https://proxy.golang.org

build:
	env GOOS=linux GOPROXY=$(GOPROXY) go build  -o bin/$(SERVICE)

clean:
	rm -rf ./bin

go_test_unit:
	go test ./...

go_test_bench:
	go test ./... -bench=. ./...