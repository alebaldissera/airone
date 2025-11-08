#!make
include .env
.ONESHELL:

all: runner runtime-all example-all

runtime-all: runtime-ts-docker

example-all: example-hello-world

clean:
	rm -r runtime/ts/{node_modules,dist} 2> /dev/null || true

runner:
	cd runner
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

deploy-example-hello-world: example-hello-world
	docker container stop example-hello-world | true
	docker container rm example-hello-world | true
	docker create --name example-hello-world -l com.github.alebaldissera.airone.function -l com.github.alebaldissera.airone.name="hello-world" -l com.github.alebaldissera.airone.timeout=30 -e HOST=$(DOCKER_INTERFACE) -e PORT=8080 -e FUNCTION_NAME=hello-world $(DOCKER_REGISTRY)/examples/hello-world:latest

example-timeout: runtime-ts-docker
	cd examples/timeout
	docker build --build-arg DOCKER_REGISTRY=$(DOCKER_REGISTRY) -t $(DOCKER_REGISTRY)/examples/timeout:latest .
	docker push $(DOCKER_REGISTRY)/examples/timeout:latest

deploy-example-timeout: example-timeout
	docker container stop example-timeout | true
	docker container rm example-timeout | true
	docker create --name example-timeout -l com.github.alebaldissera.airone.function -l com.github.alebaldissera.airone.name="timeout" -l com.github.alebaldissera.airone.timeout=30 -e HOST=$(DOCKER_INTERFACE) -e PORT=8080 -e FUNCTION_NAME=timeout $(DOCKER_REGISTRY)/examples/timeout:latest
