package config

import "flag"

type DatabaseConfig struct {
	Host     string
	Port     int
	Username string
	Password string
}

type ConfigStruct struct {
	Host       string
	Port       int
	InstanceId string
	Database   DatabaseConfig
	Registry   string
}

var config *ConfigStruct

func Init() {
	config = &ConfigStruct{}

	host := flag.String("host", "127.0.0.1", "Set the host functions will connect to")
	port := flag.Int("port", 8000, "Set the port functions will use to connect to")
	instanceId := flag.String("instance-id", "unknown-instance", "Set the instance id for identification")

	dbHost := flag.String("db-host", "127.0.0.1", "SurrealDB host")
	dbPort := flag.Int("db-port", 8080, "SurrealDB port")
	dbUser := flag.String("db-user", "airone", "SurrealDB username")
	dbPassword := flag.String("db-pws", "airone", "SurrealDB password")

	registryUrl := flag.String("registry-url", "localhost:80", "Base URL of the image registry")

	flag.Parse()

	config.Host = *host
	config.Port = *port
	config.InstanceId = *instanceId
	config.Database.Host = *dbHost
	config.Database.Port = *dbPort
	config.Database.Username = *dbUser
	config.Database.Password = *dbPassword
	config.Registry = *registryUrl
}

func Config() ConfigStruct {
	return *config
}
