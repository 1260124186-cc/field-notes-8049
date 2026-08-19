package config

import "os"

type Config struct {
	Address             string
	ReadTimeoutSeconds  int
	WriteTimeoutSeconds int
}

func Load() Config {
	address := os.Getenv("FIELD_NOTES_ADDR")
	if address == "" {
		address = "127.0.0.1:18080"
	}
	return Config{Address: address, ReadTimeoutSeconds: 5, WriteTimeoutSeconds: 5}
}

func (c Config) AddressValue() string { return c.Address }

func (c Config) TimeoutPair() (int, int) { return c.ReadTimeoutSeconds, c.WriteTimeoutSeconds }
