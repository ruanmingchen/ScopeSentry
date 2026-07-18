package config

// TrafficEngineConfig configures the fixed-path external traffic engine RPC client.
type TrafficEngineConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	BaseURL    string `mapstructure:"base_url"`
	StorageDir string `mapstructure:"storage_dir"`
}
