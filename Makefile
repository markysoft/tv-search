.DEFAULT_GOAL := build

.PHONY: fmt vet build
fmt:
	go fmt ./...
vet: fmt
	go vet ./...
build: fmt
	templ generate
	go build .
run: build
	go run ./
watch: build
	templ generate --watch --proxy="http://localhost:4000" --cmd="go run ./" --open-browser=false
clean_test:
	go clean -testcache
test: clean_test
	go test ./internal/...
