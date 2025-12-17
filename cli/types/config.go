package types

type RunnerConfig struct {
	Endpoint string `json:"endpoint"`
}

type Config struct {
	Runners []RunnerConfig `json:"runner_config"`
}
