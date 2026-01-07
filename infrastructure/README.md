# Infrastructure

This folder contains all the infrastructure required to run the software.

# Description by folder

## `monitoring`

This `docker-compose` template deploy a simple infrastructure of the following products by Grafana:

- Grafana: Dashboard.
- Grafana Alloy: Open Telemetry collector.
- Grafana Tempo: Traces store.
- Grafana Mimir: Metrics store.
- Grafana Loki: Logs store.

This template is required to collect all the telemetry data coming from the software.

## `persistency`

This `docker-compose` template deploy a simple infrastructure of the following:

- SurrealDB
- Surrealist

This template is required to provide persistency to the controller.

## `registry`

This `docker-compose` template deploy a simple infrastructure for a Docker registry:

- Docker registry: the official image to build a docker registry.
- Frontend: A simple UI to inspect the registry provided by [this project](https://github.com/Joxit/docker-registry-ui).

## `vms`

This folder contains documentation and a set of scripts to properly setup a virtual machine to deploy other infrastructure templates or the software itself.
