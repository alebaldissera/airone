package config

import "flag"

type ConfigStruct struct {
	Host       string
	Port       int
	InstanceId string
}

var config *ConfigStruct

func Init() {
	config = &ConfigStruct{}

	host := flag.String("host", "127.0.0.1", "Set the host functions will connect to")
	port := flag.Int("port", 8080, "Set the port functions will use to connect to")
	instanceId := flag.String("instance-id", "unknown-instance", "Set the instance id for identification")

	flag.Parse()

	config.Host = *host
	config.Port = *port
	config.InstanceId = *instanceId
}

func Config() ConfigStruct {
	return *config
}
