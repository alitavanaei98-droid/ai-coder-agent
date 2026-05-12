// This file should be at: agentic-tower/config/config.go
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the top-level structure for the application's configuration.
type Config struct {
	Log           LogConfig           `yaml:"log"` // New logging configuration
	Temporal      TemporalConfig      `yaml:"temporal"`
	Registry      RegistryConfig      `yaml:"registry"`
	Ledger        LedgerConfig        `yaml:"ledger"`
	ArtifactStore ArtifactStoreConfig `yaml:"artifact_store"`
}

// LogConfig holds settings for the structured logger.
type LogConfig struct {
	Level  string `yaml:"level"`  // e.g., "debug", "info", "warn", "error"
	Format string `yaml:"format"` // e.g., "text", "json"
}

// TemporalConfig holds all settings related to the Temporal connection.
type TemporalConfig struct {
	HostPort  string    `yaml:"host_port"`
	TaskQueue string    `yaml:"task_queue"`
	TLS       TLSConfig `yaml:"tls"`
}

// TLSConfig holds the file paths for the client TLS certificates.
type TLSConfig struct {
	Enabled    bool   `yaml:"enabled"`
	CertPath   string `yaml:"cert_path"`
	KeyPath    string `yaml:"key_path"`
	CAPath     string `yaml:"ca_path"`
	ServerName string `yaml:"server_name"`
}

// RegistryConfig holds the settings for the agent manifest registry.
type RegistryConfig struct {
	ManifestsDir string `yaml:"manifests_dir"`
}

// LedgerConfig holds the connection settings for the PostgreSQL database.
type LedgerConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

// ArtifactStoreConfig holds the connection settings for the S3-compatible storage.
type ArtifactStoreConfig struct {
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	UseSSL          bool   `yaml:"use_ssl"`
	BucketName      string `yaml:"bucket_name"`
}

// Load reads a configuration file from the given path and unmarshals it.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file '%s': %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config YAML: %w", err)
	}

	return &cfg, nil
}

// ========================================================================
// Corresponding config.yaml update
// ========================================================================
/*
# agentic-tower/config.yaml

# (New) Log configuration
log:
  level: "info" # Can be debug, info, warn, or error
  format: "text" # Use "json" for production environments

temporal:
  host_port: "localhost:7233"
  # ... rest of the file remains the same
*/
