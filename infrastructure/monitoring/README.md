# Monitoring

You need to deploy this template to be able to collect monitoring data from the components.

To deploy this:
```bash
docker compose create
docker compose start
```

## Setup Grafana Dashboard

Adds the following data sources:

- Loki: http://loki:3100
- Tempo: http://tempo:3200
- Prometheus: http://mimir:9009/prometheus
