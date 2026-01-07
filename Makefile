#!make
include .env
.ONESHELL:

all: runner controller runtime-all example-all

runtime-all: runtime-ts-docker

example-all: example-hello-world example-timeout

clean:
	rm -r runtime/ts/{node_modules,dist} 2> /dev/null || true

runner:
	cd runner
	go build

controller:
	cd controller
	go build

runtime-ts:
	cd runtime/ts
	pnpm i
	pnpm run build

runtime-ts-docker: runtime-ts
	cd runtime/ts
	docker build --build-arg DOCKER_REGISTRY=$(DOCKER_REGISTRY) -t $(DOCKER_REGISTRY)/runtime/node:jod-0.0.0 .
	docker push $(DOCKER_REGISTRY)/runtime/node:jod-0.0.0

example-hello-world: runtime-ts-docker
	cd examples/hello-world
	docker build --build-arg DOCKER_REGISTRY=$(DOCKER_REGISTRY) -t $(DOCKER_REGISTRY)/examples/hello-world:latest .
	docker push $(DOCKER_REGISTRY)/examples/hello-world:latest

example-timeout: runtime-ts-docker
	cd examples/timeout
	docker build --build-arg DOCKER_REGISTRY=$(DOCKER_REGISTRY) -t $(DOCKER_REGISTRY)/examples/timeout:latest .
	docker push $(DOCKER_REGISTRY)/examples/timeout:latest
