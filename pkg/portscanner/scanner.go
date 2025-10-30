package portscanner

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/MhasbiM/gofar/internal/models"
	"golang.org/x/crypto/ssh"
)

// Scanner scans for open ports on a remote host
type Scanner struct {
	client  *ssh.Client
	timeout time.Duration
}

// NewScanner creates a new port scanner
func NewScanner(client *ssh.Client) *Scanner {
	return &Scanner{
		client:  client,
		timeout: 2 * time.Second, // Faster timeout
	}
}

// ScanCommonPorts scans commonly used ports concurrently
func (s *Scanner) ScanCommonPorts() ([]models.OpenPort, error) {
	commonPorts := []int{
		22, 80, 443, 3000, 3306, 5432, 6379, 8000, 8080, 8443, 9000, 27017,
	}

	return s.scanPortsConcurrent(commonPorts)
}

// scanPortsConcurrent scans multiple ports concurrently
func (s *Scanner) scanPortsConcurrent(ports []int) ([]models.OpenPort, error) {
	var (
		openPorts []models.OpenPort
		mu        sync.Mutex
		wg        sync.WaitGroup
	)

	// Limit concurrent scans
	semaphore := make(chan struct{}, 10)

	for _, port := range ports {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()

			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			if isOpen, serviceName := s.checkPort(p); isOpen {
				mu.Lock()
				openPorts = append(openPorts, models.OpenPort{
					Port:        p,
					ServiceName: serviceName,
					Protocol:    "tcp",
				})
				mu.Unlock()
			}
		}(port)
	}

	wg.Wait()
	return openPorts, nil
}

// checkPort checks if a port is open on the remote host with timeout
func (s *Scanner) checkPort(port int) (bool, string) {
	address := fmt.Sprintf("localhost:%d", port)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	// Channel for result
	resultChan := make(chan bool, 1)

	go func() {
		conn, err := s.client.Dial("tcp", address)
		if err != nil {
			resultChan <- false
			return
		}
		conn.Close()
		resultChan <- true
	}()

	select {
	case result := <-resultChan:
		if result {
			return true, getServiceName(port)
		}
		return false, ""
	case <-ctx.Done():
		return false, ""
	}
}

// getServiceName returns the common service name for a port
func getServiceName(port int) string {
	services := map[int]string{
		20:    "FTP Data",
		21:    "FTP",
		22:    "SSH",
		23:    "Telnet",
		25:    "SMTP",
		53:    "DNS",
		80:    "HTTP",
		110:   "POP3",
		143:   "IMAP",
		443:   "HTTPS",
		465:   "SMTPS",
		587:   "SMTP",
		993:   "IMAPS",
		995:   "POP3S",
		3000:  "Node.js Dev",
		3306:  "MySQL",
		5432:  "PostgreSQL",
		5984:  "CouchDB",
		6379:  "Redis",
		8000:  "HTTP Alt",
		8080:  "HTTP Proxy",
		8443:  "HTTPS Alt",
		8888:  "HTTP Alt",
		9000:  "HTTP Alt",
		27017: "MongoDB",
	}

	if name, ok := services[port]; ok {
		return name
	}
	return "Unknown"
}

// FindAvailablePort finds an available port on localhost
func FindAvailablePort(preferredPort int) (int, error) {
	// Try preferred port first
	if preferredPort > 0 && isPortAvailable(preferredPort) {
		return preferredPort, nil
	}

	// Try to find a random available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()

	addr := listener.Addr().(*net.TCPAddr)
	return addr.Port, nil
}

// isPortAvailable checks if a port is available on localhost
func isPortAvailable(port int) bool {
	address := fmt.Sprintf("127.0.0.1:%d", port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return false
	}
	listener.Close()

	// Double check with a quick dial
	conn, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
	if err == nil {
		conn.Close()
		return false
	}

	return true
}
