package config

// Config is a parsed configuration.
type Config struct{ Name string }

// ParseConfig reads a configuration document.
func ParseConfig(data []byte) (Config, error) {
	return Config{Name: string(data)}, nil
}
