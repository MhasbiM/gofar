package config

import (
	"github.com/MhasbiM/gofar/internal/models"
	"github.com/MhasbiM/gofar/internal/ssh"
	"github.com/MhasbiM/gofar/internal/storage"
	"github.com/MhasbiM/gofar/pkg/portscanner"
)

// Manager handles auto-starting of saved forwards
type Manager struct {
	storage       *storage.Storage
	config        *models.Config
	activeClients map[string]*ssh.Client
}

// NewManager creates a new config manager
func NewManager(store *storage.Storage) (*Manager, error) {
	config, err := store.Load()
	if err != nil {
		return nil, err
	}

	return &Manager{
		storage:       store,
		config:        config,
		activeClients: make(map[string]*ssh.Client),
	}, nil
}

// AutoStartForwards starts all forwards marked for auto-start
func (m *Manager) AutoStartForwards() error {
	// Group forwards by connection
	forwardsByConn := make(map[string][]models.PortForward)
	for _, forward := range m.config.PortForwards {
		if forward.AutoStart {
			forwardsByConn[forward.ConnectionID] = append(
				forwardsByConn[forward.ConnectionID],
				forward,
			)
		}
	}

	// Start forwards for each connection
	for connID, forwards := range forwardsByConn {
		// Find connection
		var conn *models.SSHConnection
		for i := range m.config.Connections {
			if m.config.Connections[i].ID == connID {
				conn = &m.config.Connections[i]
				break
			}
		}

		if conn == nil {
			continue
		}

		// Connect to SSH
		client := ssh.NewClient(conn)
		if err := client.Connect(); err != nil {
			continue // Skip failed connections
		}

		m.activeClients[connID] = client

		// Start each forward
		for _, forward := range forwards {
			// Check if port is available, find alternative if not
			localPort, err := portscanner.FindAvailablePort(forward.LocalPort)
			if err != nil {
				continue
			}

			// Update port if different
			if localPort != forward.LocalPort {
				forward.LocalPort = localPort
				m.updateForwardPort(forward.ID, localPort)
			}

			// Start the forward
			client.StartForward(
				forward.ID,
				forward.LocalHost,
				localPort,
				forward.RemotePort,
			)
		}
	}

	return nil
}

// updateForwardPort updates the local port for a forward in config
func (m *Manager) updateForwardPort(forwardID string, newPort int) {
	for i := range m.config.PortForwards {
		if m.config.PortForwards[i].ID == forwardID {
			m.config.PortForwards[i].LocalPort = newPort
			m.storage.Save(m.config)
			break
		}
	}
}

// GetActiveClients returns the map of active SSH clients
func (m *Manager) GetActiveClients() map[string]*ssh.Client {
	return m.activeClients
}

// Cleanup disconnects all active clients
func (m *Manager) Cleanup() {
	for _, client := range m.activeClients {
		client.Disconnect()
	}
}
