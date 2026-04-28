IMAGE_NAME=golang:1.26
CONTAINER_ENGINE?=$(shell command -v docker 2>/dev/null || command -v podman 2>/dev/null)

default: \
	generate \

reset-docs:
	git checkout HEAD -- ./group-list.md ./wg-*/README.md ./project-*/README.md ./sig-*/README.md ./committee-*/README.md

generate:
	go run ./generator/app.go

generate-containerized:
	$(CONTAINER_ENGINE) run --rm -e WHAT -v $(shell pwd):/go/src/app $(IMAGE_NAME) make -C /go/src/app generate

verify:
	@hack/verify.sh

test:
	go test -v ./generator/...

.PHONY: default reset-docs generate generate-containerized verify test
