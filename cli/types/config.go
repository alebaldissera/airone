package types

type RunnerConfig struct {
	Endpoint string `json:"endpoint"`
}

type ControllerConfig struct {
	Endpoint string `json:"endpoint"`
}

type Config struct {
	Runners     map[string]RunnerConfig     `json:"runner_config"`
	Controllers map[string]ControllerConfig `json:"controller_config"`
}
