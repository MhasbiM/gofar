package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/MhasbiM/gofar/internal/models"
)

const configFileName = "gofar-config.json"

// Storage handles persistent storage of connections and port forwards
type Storage struct {
	configPath string
}

// New creates a new Storage instance
func New() (*Storage, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, ".config", "gofar")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	return &Storage{
		configPath: filepath.Join(configDir, configFileName),
	}, nil
}

// Load reads the configuration from disk
func (s *Storage) Load() (*models.Config, error) {
	config := &models.Config{
		Connections:  []models.SSHConnection{},
		PortForwards: []models.PortForward{},
	}

	data, err := os.ReadFile(s.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	// Decrypt connections
	for i := range config.Connections {
		if err := config.Connections[i].Decrypt(); err != nil {
			// Skip corrupted entries
			continue
		}
	}

	return config, nil
}

// Save writes the configuration to disk
func (s *Storage) Save(config *models.Config) error {
	// Create a copy for encryption
	saveCfg := &models.Config{
		Connections:  make([]models.SSHConnection, len(config.Connections)),
		PortForwards: config.PortForwards,
	}

	// Encrypt connections
	for i, conn := range config.Connections {
		saveCfg.Connections[i] = conn
		if err := saveCfg.Connections[i].Encrypt(); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(saveCfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.configPath, data, 0600) // More secure permissions
}
