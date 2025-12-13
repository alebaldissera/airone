package config

import "flag"

type ConfigStruct struct {
	Host string
	Port int
}

var config *ConfigStruct

func Init() {
	config = &ConfigStruct{}

	host := flag.String("host", "127.0.0.1", "Set the host functions will connect to")
	port := flag.Int("port", 8080, "Set the port functions will use to connect to")

	flag.Parse()

	config.Host = *host
	config.Port = *port
}

func Config() ConfigStruct {
	return *config
}
