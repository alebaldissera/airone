.ONESHELL:

all: function-orchestrator runtime-all

runtime-all: runtime-ts

clean:
	rm orchestrator/orchestrator 2> /dev/null || true
	rm -r runtime/ts/{node_modules,dist} 2> /dev/null || true

function-orchestrator:
	cd orchestrator
	go build

runtime-ts:
	cd runtime/ts
	pnpm i
	pnpm run build

runtime-ts-docker:
	cd runtime/ts
	docker build -t 192.168.122.3:80/runtime/node:jod-0.0.0 .
	docker push 192.168.122.3:80/runtime/node:jod-0.0.0

example-hello-world: runtime-ts-docker
	cd examples/hello-world
	docker build -t 192.168.122.3:80/examples/hello-world:latest .
	docker push 192.168.122.3:80/examples/hello-world:latest
