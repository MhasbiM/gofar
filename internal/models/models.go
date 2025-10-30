package models

import (
	"time"

	"github.com/MhasbiM/gofar/pkg/crypto"
)

// SSHConnection represents a saved SSH connection
type SSHConnection struct {
	ID        string    `json:"id"`
	Label     string    `json:"label"`    // Not encrypted
	Host      string    `json:"host"`     // Encrypted
	Port      int       `json:"port"`     // Not encrypted
	Username  string    `json:"username"` // Encrypted
	Password  string    `json:"password"` // Encrypted
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Encrypt encrypts sensitive fields
func (c *SSHConnection) Encrypt() error {
	key := crypto.GetMachineKey()

	encHost, err := crypto.Encrypt(c.Host, key)
	if err != nil {
		return err
	}
	c.Host = encHost

	encUser, err := crypto.Encrypt(c.Username, key)
	if err != nil {
		return err
	}
	c.Username = encUser

	encPass, err := crypto.Encrypt(c.Password, key)
	if err != nil {
		return err
	}
	c.Password = encPass

	return nil
}

// Decrypt decrypts sensitive fields
func (c *SSHConnection) Decrypt() error {
	key := crypto.GetMachineKey()

	decHost, err := crypto.Decrypt(c.Host, key)
	if err != nil {
		return err
	}
	c.Host = decHost

	decUser, err := crypto.Decrypt(c.Username, key)
	if err != nil {
		return err
	}
	c.Username = decUser

	decPass, err := crypto.Decrypt(c.Password, key)
	if err != nil {
		return err
	}
	c.Password = decPass

	return nil
}

// PortForward represents a port forwarding configuration
type PortForward struct {
	ID           string `json:"id"`
	ConnectionID string `json:"connection_id"`
	RemotePort   int    `json:"remote_port"`
	LocalHost    string `json:"local_host"`
	LocalPort    int    `json:"local_port"`
	AutoStart    bool   `json:"auto_start"`
	Active       bool   `json:"-"` // Runtime status, not saved
}

// OpenPort represents an open port detected on remote server
type OpenPort struct {
	Port        int
	ServiceName string
	Protocol    string
}

// Config holds application configuration
type Config struct {
	Connections  []SSHConnection `json:"connections"`
	PortForwards []PortForward   `json:"port_forwards"`
}
