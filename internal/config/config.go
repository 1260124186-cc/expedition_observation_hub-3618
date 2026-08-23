package config

import "os"

type Config struct {
	Address     string
	WorkerCount int
}

func Load() Config {
	address := os.Getenv("OBSERVATION_ADDR")
	if address == "" {
		address = "127.0.0.1:18080"
	}
	return Config{Address: address, WorkerCount: 2}
}
