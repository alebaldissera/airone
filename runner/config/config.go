package config

import "flag"

type ConfigStruct struct {
	Host         string
	Port         int
	InstanceId   string
	OtelEndpoint string
}

var config *ConfigStruct

func Init() {
	config = &ConfigStruct{}

	host := flag.String("host", "127.0.0.1", "Set the host functions will connect to")
	port := flag.Int("port", 10080, "Set the port functions will use to connect to")
	instanceId := flag.String("instance-id", "unknown-instance", "Set the instance id for identification")
	otelEndpoint := flag.String("otel-endpoint", "localhost:4318", "Set the OTEL endpoint as [HOST]:[PORT]")

	flag.Parse()

	config.Host = *host
	config.Port = *port
	config.InstanceId = *instanceId
	config.OtelEndpoint = *otelEndpoint
}

func Config() ConfigStruct {
	return *config
}
