package ssh

import (
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/MhasbiM/gofar/internal/models"
	"golang.org/x/crypto/ssh"
)

// Client manages SSH connections and port forwarding
type Client struct {
	connection *models.SSHConnection
	client     *ssh.Client
	forwards   map[string]*Forward
	mu         sync.RWMutex
}

// Forward represents an active port forward
type Forward struct {
	LocalAddr  string
	RemoteAddr string
	Listener   net.Listener
	Done       chan struct{}
	Error      error
}

// NewClient creates a new SSH client
func NewClient(conn *models.SSHConnection) *Client {
	return &Client{
		connection: conn,
		forwards:   make(map[string]*Forward),
	}
}

// Connect establishes an SSH connection
func (c *Client) Connect() error {
	config := &ssh.ClientConfig{
		User: c.connection.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(c.connection.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	address := fmt.Sprintf("%s:%d", c.connection.Host, c.connection.Port)
	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.client = client
	return nil
}

// Disconnect closes the SSH connection and all forwards
func (c *Client) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Stop all forwards
	for id := range c.forwards {
		c.stopForwardLocked(id)
	}

	if c.client != nil {
		return c.client.Close()
	}
	return nil
}

// GetClient returns the underlying SSH client
func (c *Client) GetClient() *ssh.Client {
	return c.client
}

// StartForward starts a local port forward
func (c *Client) StartForward(id string, localHost string, localPort int, remotePort int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client == nil {
		return fmt.Errorf("not connected")
	}

	// Check if forward already exists
	if _, exists := c.forwards[id]; exists {
		return fmt.Errorf("forward already exists")
	}

	localAddr := fmt.Sprintf("%s:%d", localHost, localPort)
	remoteAddr := fmt.Sprintf("localhost:%d", remotePort)

	listener, err := net.Listen("tcp", localAddr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", localAddr, err)
	}

	forward := &Forward{
		LocalAddr:  localAddr,
		RemoteAddr: remoteAddr,
		Listener:   listener,
		Done:       make(chan struct{}),
	}

	c.forwards[id] = forward

	// Start accepting connections in a goroutine
	go c.handleForward(forward)

	return nil
}

// StopForward stops a port forward
func (c *Client) StopForward(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.stopForwardLocked(id)
}

// stopForwardLocked stops a forward without locking (internal use)
func (c *Client) stopForwardLocked(id string) error {
	forward, exists := c.forwards[id]
	if !exists {
		return fmt.Errorf("forward not found")
	}

	close(forward.Done)
	if forward.Listener != nil {
		forward.Listener.Close()
	}

	delete(c.forwards, id)
	return nil
}

// handleForward handles incoming connections and forwards them
func (c *Client) handleForward(forward *Forward) {
	for {
		select {
		case <-forward.Done:
			return
		default:
			forward.Listener.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second))
			localConn, err := forward.Listener.Accept()
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				forward.Error = err
				return
			}

			go c.forwardConnection(localConn, forward.RemoteAddr)
		}
	}
}

// forwardConnection forwards a single connection
func (c *Client) forwardConnection(localConn net.Conn, remoteAddr string) {
	defer localConn.Close()

	remoteConn, err := c.client.Dial("tcp", remoteAddr)
	if err != nil {
		return
	}
	defer remoteConn.Close()

	// Bidirectional copy
	done := make(chan struct{}, 2)

	go func() {
		io.Copy(remoteConn, localConn)
		done <- struct{}{}
	}()

	go func() {
		io.Copy(localConn, remoteConn)
		done <- struct{}{}
	}()

	<-done
}

// IsConnected returns true if the client is connected
func (c *Client) IsConnected() bool {
	return c.client != nil
}

// GetForwards returns a copy of active forwards
func (c *Client) GetForwards() map[string]*Forward {
	c.mu.RLock()
	defer c.mu.RUnlock()

	forwards := make(map[string]*Forward)
	for k, v := range c.forwards {
		forwards[k] = v
	}
	return forwards
}
