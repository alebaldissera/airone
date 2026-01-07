package config

import "flag"

type ConfigStruct struct {
	Host               string
	Port               int
	InstanceId         string
	OtelEndpoint       string
	ControllerEndpoint string
	ControllerHost     string
}

var config *ConfigStruct

func Init() {
	config = &ConfigStruct{}

	host := flag.String("host", "127.0.0.1", "Set the host functions will connect to")
	port := flag.Int("port", 8080, "Set the port functions will use to connect to")
	controllerHost := flag.String("controller-host", "127.0.0.1", "Set the host the controller will use to contact this controller")
	instanceId := flag.String("instance-id", "unknown-instance", "Set the instance id for identification")
	otelEndpoint := flag.String("otel-endpoint", "localhost:4318", "Set the OTEL endpoint as [HOST]:[PORT]")
	controllerEndpoint := flag.String("controller-endpoint", "localhost:9000", "Set the controller endpoint")

	flag.Parse()

	config.Host = *host
	config.Port = *port
	config.InstanceId = *instanceId
	config.OtelEndpoint = *otelEndpoint
	config.ControllerEndpoint = *controllerEndpoint
	config.ControllerHost = *controllerHost
}

func Config() ConfigStruct {
	return *config
}
