package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/MhasbiM/gofar/internal/models"
	"github.com/MhasbiM/gofar/internal/ssh"
	"github.com/MhasbiM/gofar/internal/storage"
	"github.com/MhasbiM/gofar/pkg/portscanner"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Screen types
type Screen int

const (
	ScreenConnectionList Screen = iota
	ScreenAddConnection
	ScreenConnectionDetail
	ScreenAddForward
	ScreenScanningPorts
)

// Model represents the application state
type Model struct {
	screen        Screen
	width         int
	height        int
	config        *models.Config
	storage       *storage.Storage
	currentConn   *models.SSHConnection
	activeClients map[string]*ssh.Client
	openPorts     []models.OpenPort

	// UI state
	inputs        []textinput.Model
	spinner       spinner.Model
	cursor        int
	tableCursor   int
	forwardCursor int
	focusedField  int
	message       string
	err           error
	quitting      bool
	loading       bool
}

// Styles
var (
	// Colors - Blue Theme
	primaryColor   = lipgloss.Color("#0EA5E9") // Sky Blue
	secondaryColor = lipgloss.Color("#3B82F6") // Blue
	accentColor    = lipgloss.Color("#60A5FA") // Light Blue
	dangerColor    = lipgloss.Color("#EF4444") // Red
	mutedColor     = lipgloss.Color("#6B7280") // Gray
	bgColor        = lipgloss.Color("#1F2937") // Dark Gray
	successColor   = lipgloss.Color("#10B981") // Green

	// Header styles
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(secondaryColor).
			Padding(0, 2).
			MarginBottom(1)

	// Table styles
	tableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(primaryColor).
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(mutedColor)

	tableRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E5E7EB"))

	tableRowSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(secondaryColor).
				Bold(true)

	// Status styles
	statusActiveStyle = lipgloss.NewStyle().
				Foreground(successColor).
				Bold(true)

	statusInactiveStyle = lipgloss.NewStyle().
				Foreground(mutedColor)

	// Message styles
	successStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(dangerColor).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(primaryColor)

	// Form styles
	formLabelStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Width(20)

	formBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(mutedColor).
			Padding(1, 2).
			MarginTop(1)

	// Button styles
	buttonStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(secondaryColor).
			Padding(0, 3).
			MarginRight(2)

	buttonActiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(primaryColor).
				Padding(0, 3).
				MarginRight(2).
				Bold(true)

	// Help text
	helpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)
)

// New creates a new model
func New() (*Model, error) {
	store, err := storage.New()
	if err != nil {
		return nil, err
	}

	config, err := store.Load()
	if err != nil {
		return nil, err
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(primaryColor)

	return &Model{
		screen:        ScreenConnectionList,
		config:        config,
		storage:       store,
		activeClients: make(map[string]*ssh.Client),
		spinner:       s,
	}, nil
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update handles messages
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Global keys
		switch msg.String() {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "q":
			if m.screen == ScreenConnectionList {
				m.quitting = true
				return m, tea.Quit
			}
		}

	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	// Screen-specific updates
	switch m.screen {
	case ScreenConnectionList:
		return m.updateConnectionList(msg)
	case ScreenAddConnection:
		return m.updateAddConnection(msg)
	case ScreenConnectionDetail:
		return m.updateConnectionDetail(msg)
	case ScreenAddForward:
		return m.updateAddForward(msg)
	case ScreenScanningPorts:
		return m.updateScanning(msg)
	}

	return m, nil
}

// View renders the UI
func (m *Model) View() string {
	if m.quitting {
		return "\n  " + successStyle.Render("✓") + " Goodbye!\n\n"
	}

	var s strings.Builder

	// Header
	s.WriteString(headerStyle.Render("⚡ GoFar - SSH Port Forwarding Manager"))
	s.WriteString("\n\n")

	// Screen content
	switch m.screen {
	case ScreenConnectionList:
		s.WriteString(m.viewConnectionList())
	case ScreenAddConnection:
		s.WriteString(m.viewAddConnection())
	case ScreenConnectionDetail:
		s.WriteString(m.viewConnectionDetail())
	case ScreenAddForward:
		s.WriteString(m.viewAddForward())
	case ScreenScanningPorts:
		s.WriteString(m.viewScanning())
	}

	// Status message
	if m.message != "" {
		s.WriteString("\n")
		if m.err != nil {
			s.WriteString(errorStyle.Render("✗ " + m.message))
		} else {
			s.WriteString(successStyle.Render("✓ " + m.message))
		}
	}

	return s.String()
}

// Connection List Screen
func (m *Model) updateConnectionList(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.tableCursor > 0 {
				m.tableCursor--
			}
		case "down", "j":
			if m.tableCursor < len(m.config.Connections)-1 {
				m.tableCursor++
			}
		case "n":
			m.screen = ScreenAddConnection
			m.initConnectionForm()
			m.message = ""
			m.err = nil
		case "enter":
			if len(m.config.Connections) > 0 && m.tableCursor < len(m.config.Connections) {
				m.currentConn = &m.config.Connections[m.tableCursor]
				m.screen = ScreenConnectionDetail
				m.forwardCursor = 0
				m.message = ""
				m.err = nil
			}
		case "d":
			if len(m.config.Connections) > 0 && m.tableCursor < len(m.config.Connections) {
				m.config.Connections = append(
					m.config.Connections[:m.tableCursor],
					m.config.Connections[m.tableCursor+1:]...,
				)
				m.storage.Save(m.config)
				if m.tableCursor >= len(m.config.Connections) && m.tableCursor > 0 {
					m.tableCursor--
				}
				m.message = "Connection deleted"
				m.err = nil
			}
		}
	}
	return m, nil
}

func (m *Model) viewConnectionList() string {
	var s strings.Builder

	s.WriteString(tableHeaderStyle.Render("SSH CONNECTIONS"))
	s.WriteString("\n\n")

	if len(m.config.Connections) == 0 {
		s.WriteString(infoStyle.Render("  No connections configured yet."))
		s.WriteString("\n\n")
		s.WriteString(helpStyle.Render("  Press 'n' to add a new connection"))
		return s.String()
	}

	// Table header
	s.WriteString(fmt.Sprintf("  %-3s %-25s %-30s %-15s %-10s\n",
		"#", "LABEL", "HOST", "USERNAME", "STATUS"))
	s.WriteString(strings.Repeat("─", 90))
	s.WriteString("\n")

	// Table rows
	for i, conn := range m.config.Connections {
		style := tableRowStyle
		prefix := "  "

		if i == m.tableCursor {
			style = tableRowSelectedStyle
			prefix = "▶ "
		}

		// Check if connected
		status := statusInactiveStyle.Render("○ Idle")
		if client, ok := m.activeClients[conn.ID]; ok && client.IsConnected() {
			status = statusActiveStyle.Render("● Active")
		}

		line := fmt.Sprintf("%s%-3d %-25s %-30s %-15s %s",
			prefix,
			i+1,
			truncate(conn.Label, 25),
			fmt.Sprintf("%s:%d", truncate(conn.Host, 20), conn.Port),
			truncate(conn.Username, 15),
			status)

		s.WriteString(style.Render(line))
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("  n: new connection  │  enter: manage forwards  │  d: delete  │  ↑↓: navigate  │  q: quit"))

	return s.String()
}

// Add Connection Screen
func (m *Model) initConnectionForm() {
	m.inputs = make([]textinput.Model, 5)

	labels := []string{"Label", "Host", "Port", "Username", "Password"}
	placeholders := []string{
		"My Server",
		"192.168.1.100",
		"22",
		"root",
		"password",
	}

	for i := range m.inputs {
		m.inputs[i] = textinput.New()
		m.inputs[i].Placeholder = placeholders[i]
		m.inputs[i].CharLimit = 100

		if labels[i] == "Password" {
			m.inputs[i].EchoMode = textinput.EchoPassword
		}
	}

	m.inputs[0].Focus()
	m.focusedField = 0
}

func (m *Model) updateAddConnection(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.screen = ScreenConnectionList
			m.message = ""
			m.err = nil
			return m, nil
		case "enter":
			if m.focusedField == len(m.inputs)-1 {
				return m.saveConnection()
			}
			m.inputs[m.focusedField].Blur()
			m.focusedField++
			if m.focusedField < len(m.inputs) {
				return m, m.inputs[m.focusedField].Focus()
			}
		case "tab", "down":
			m.inputs[m.focusedField].Blur()
			m.focusedField = (m.focusedField + 1) % len(m.inputs)
			return m, m.inputs[m.focusedField].Focus()
		case "shift+tab", "up":
			m.inputs[m.focusedField].Blur()
			m.focusedField--
			if m.focusedField < 0 {
				m.focusedField = len(m.inputs) - 1
			}
			return m, m.inputs[m.focusedField].Focus()
		}
	}

	var cmd tea.Cmd
	m.inputs[m.focusedField], cmd = m.inputs[m.focusedField].Update(msg)
	return m, cmd
}

func (m *Model) viewAddConnection() string {
	var s strings.Builder

	s.WriteString(tableHeaderStyle.Render("NEW CONNECTION"))
	s.WriteString("\n\n")

	formContent := strings.Builder{}
	labels := []string{"Label", "Host", "Port", "Username", "Password"}

	for i, label := range labels {
		formContent.WriteString(formLabelStyle.Render(label + ":"))
		formContent.WriteString(" ")
		formContent.WriteString(m.inputs[i].View())
		formContent.WriteString("\n")
		if i < len(labels)-1 {
			formContent.WriteString("\n")
		}
	}

	s.WriteString(formBoxStyle.Render(formContent.String()))
	s.WriteString("\n\n")

	// Buttons
	saveBtn := buttonStyle.Render(" Save ")
	if m.focusedField == len(m.inputs)-1 {
		saveBtn = buttonActiveStyle.Render(" Save ")
	}
	cancelBtn := buttonStyle.Render(" Cancel (esc) ")

	s.WriteString("  " + saveBtn + cancelBtn)
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("  tab/shift+tab: navigate fields  │  enter: save  │  esc: cancel"))

	return s.String()
}

func (m *Model) saveConnection() (tea.Model, tea.Cmd) {
	label := strings.TrimSpace(m.inputs[0].Value())
	host := strings.TrimSpace(m.inputs[1].Value())
	portStr := strings.TrimSpace(m.inputs[2].Value())
	username := strings.TrimSpace(m.inputs[3].Value())
	password := m.inputs[4].Value()

	if label == "" || host == "" || username == "" || password == "" {
		m.err = fmt.Errorf("validation error")
		m.message = "All fields are required"
		return m, nil
	}

	port := 22
	if portStr != "" {
		fmt.Sscanf(portStr, "%d", &port)
	}

	conn := models.SSHConnection{
		ID:        fmt.Sprintf("conn-%d-%d", time.Now().Unix(), len(m.config.Connections)+1),
		Label:     label,
		Host:      host,
		Port:      port,
		Username:  username,
		Password:  password,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	m.config.Connections = append(m.config.Connections, conn)
	m.storage.Save(m.config)

	m.screen = ScreenConnectionList
	m.message = "Connection saved successfully"
	m.err = nil
	m.tableCursor = len(m.config.Connections) - 1

	return m, nil
}

// Connection Detail Screen (with Active Forwards)
func (m *Model) updateConnectionDetail(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			// Disconnect if connected
			if client, ok := m.activeClients[m.currentConn.ID]; ok {
				client.Disconnect()
				delete(m.activeClients, m.currentConn.ID)
			}
			m.screen = ScreenConnectionList
			m.currentConn = nil
			m.message = ""
			m.err = nil
		case "c":
			// Connect to server
			return m.connectToServer()
		case "n":
			// Add new forward
			m.screen = ScreenScanningPorts
			return m.scanPorts()
		case "d":
			// Delete forward
			if m.forwardCursor < len(m.config.PortForwards) {
				forwards := m.getForwardsForConnection(m.currentConn.ID)
				if m.forwardCursor < len(forwards) {
					forward := forwards[m.forwardCursor]
					// Stop forward
					if client, ok := m.activeClients[m.currentConn.ID]; ok {
						client.StopForward(forward.ID)
					}
					// Remove from config
					m.removeForward(forward.ID)
					m.message = "Forward deleted"
					m.err = nil
					if m.forwardCursor >= len(forwards)-1 && m.forwardCursor > 0 {
						m.forwardCursor--
					}
				}
			}
		case "up", "k":
			if m.forwardCursor > 0 {
				m.forwardCursor--
			}
		case "down", "j":
			forwards := m.getForwardsForConnection(m.currentConn.ID)
			if m.forwardCursor < len(forwards)-1 {
				m.forwardCursor++
			}
		case "r":
			// Restart forward
			if m.forwardCursor < len(m.config.PortForwards) {
				forwards := m.getForwardsForConnection(m.currentConn.ID)
				if m.forwardCursor < len(forwards) {
					forward := forwards[m.forwardCursor]
					if client, ok := m.activeClients[m.currentConn.ID]; ok && client.IsConnected() {
						client.StopForward(forward.ID)
						client.StartForward(forward.ID, forward.LocalHost, forward.LocalPort, forward.RemotePort)
						m.message = "Forward restarted"
						m.err = nil
					}
				}
			}
		}
	}
	return m, nil
}

func (m *Model) viewConnectionDetail() string {
	var s strings.Builder

	s.WriteString(tableHeaderStyle.Render("CONNECTION: " + m.currentConn.Label))
	s.WriteString("\n\n")

	// Connection info
	isConnected := false
	if client, ok := m.activeClients[m.currentConn.ID]; ok && client.IsConnected() {
		isConnected = true
	}

	infoBox := strings.Builder{}
	infoBox.WriteString(formLabelStyle.Render("Host:") + "        " + m.currentConn.Host + ":" + fmt.Sprint(m.currentConn.Port) + "\n")
	infoBox.WriteString(formLabelStyle.Render("Username:") + "    " + m.currentConn.Username + "\n")

	status := statusInactiveStyle.Render("○ Disconnected")
	if isConnected {
		status = statusActiveStyle.Render("● Connected")
	}
	infoBox.WriteString(formLabelStyle.Render("Status:") + "      " + status)

	s.WriteString(formBoxStyle.Render(infoBox.String()))
	s.WriteString("\n\n")

	// Active forwards table
	s.WriteString(tableHeaderStyle.Render("ACTIVE FORWARDS"))
	s.WriteString("\n\n")

	forwards := m.getForwardsForConnection(m.currentConn.ID)

	if len(forwards) == 0 {
		s.WriteString(infoStyle.Render("  No forwards configured for this connection."))
		s.WriteString("\n\n")
		if isConnected {
			s.WriteString(helpStyle.Render("  Press 'n' to add a new forward"))
		} else {
			s.WriteString(helpStyle.Render("  Press 'c' to connect, then 'n' to add forwards"))
		}
	} else {
		// Table header
		s.WriteString(fmt.Sprintf("  %-3s %-20s %-25s %-15s\n",
			"#", "LOCAL", "REMOTE", "STATUS"))
		s.WriteString(strings.Repeat("─", 70))
		s.WriteString("\n")

		// Table rows
		for i, forward := range forwards {
			style := tableRowStyle
			prefix := "  "

			if i == m.forwardCursor {
				style = tableRowSelectedStyle
				prefix = "▶ "
			}

			status := statusInactiveStyle.Render("○ Stopped")
			if isConnected {
				status = statusActiveStyle.Render("● Running")
			}

			line := fmt.Sprintf("%s%-3d %-20s %-25s %s",
				prefix,
				i+1,
				fmt.Sprintf("%s:%d", forward.LocalHost, forward.LocalPort),
				fmt.Sprintf("localhost:%d", forward.RemotePort),
				status)

			s.WriteString(style.Render(line))
			s.WriteString("\n")
		}

		s.WriteString("\n")
	}

	// Help text
	if !isConnected {
		s.WriteString(helpStyle.Render("  c: connect  │  esc: back  │  q: quit"))
	} else {
		s.WriteString(helpStyle.Render("  n: new forward  │  d: delete  │  r: restart  │  ↑↓: navigate  │  esc: disconnect & back"))
	}

	return s.String()
}

// Scanning Ports Screen
func (m *Model) updateScanning(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case scanCompleteMsg:
		m.openPorts = msg
		m.screen = ScreenAddForward
		m.initForwardForm()
		m.loading = false
		return m, nil
	case scanErrorMsg:
		m.err = msg
		m.message = fmt.Sprintf("Failed to scan ports: %v", msg)
		m.screen = ScreenConnectionDetail
		m.loading = false
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "esc" {
			m.screen = ScreenConnectionDetail
			m.loading = false
			return m, nil
		}
	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, cmd
}

func (m *Model) viewScanning() string {
	var s strings.Builder

	s.WriteString("\n\n")
	s.WriteString("  " + m.spinner.View() + " ")
	s.WriteString(infoStyle.Render("Scanning remote ports..."))
	s.WriteString("\n\n")
	s.WriteString(lipgloss.NewStyle().Foreground(mutedColor).Render("  This may take a few seconds"))
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("  Press ESC to cancel"))

	return s.String()
}

type scanCompleteMsg []models.OpenPort
type scanErrorMsg error

func (m *Model) scanPorts() (tea.Model, tea.Cmd) {
	m.loading = true

	return m, tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			client, ok := m.activeClients[m.currentConn.ID]
			if !ok || !client.IsConnected() {
				return scanErrorMsg(fmt.Errorf("not connected"))
			}

			scanner := portscanner.NewScanner(client.GetClient())
			ports, err := scanner.ScanCommonPorts()
			if err != nil {
				return scanErrorMsg(err)
			}

			return scanCompleteMsg(ports)
		},
	)
}

// Add Forward Screen
func (m *Model) initForwardForm() {
	m.inputs = make([]textinput.Model, 3)

	// Remote port selection
	m.inputs[0] = textinput.New()
	m.inputs[0].Placeholder = "Select from list or enter port number"
	m.inputs[0].CharLimit = 5
	m.inputs[0].Focus()

	// Local host
	m.inputs[1] = textinput.New()
	m.inputs[1].Placeholder = "127.0.0.1"
	m.inputs[1].SetValue("127.0.0.1")
	m.inputs[1].CharLimit = 50

	// Local port
	m.inputs[2] = textinput.New()
	m.inputs[2].Placeholder = "Local port"
	m.inputs[2].CharLimit = 5

	m.focusedField = 0
	m.cursor = 0
}

func (m *Model) updateAddForward(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.screen = ScreenConnectionDetail
			m.message = ""
			m.err = nil
			return m, nil
		case "up", "k":
			// Only navigate port list if we're in the port selection area
			if m.focusedField == 0 && m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down", "j":
			// Only navigate port list if we're in the port selection area
			if m.focusedField == 0 && m.cursor < len(m.openPorts)-1 {
				m.cursor++
			}
			return m, nil
		case "enter":
			// Select port from list and move to next field
			if m.focusedField == 0 && len(m.openPorts) > 0 && m.cursor < len(m.openPorts) {
				port := m.openPorts[m.cursor]
				m.inputs[0].SetValue(fmt.Sprint(port.Port))
				m.inputs[2].SetValue(fmt.Sprint(port.Port))
				m.inputs[0].Blur()
				m.focusedField = 1
				cmd := m.inputs[1].Focus()
				return m, cmd
			}
			// If on last field, save
			if m.focusedField == len(m.inputs)-1 {
				return m.saveForward()
			}
			return m, nil
		case "tab":
			if m.focusedField < len(m.inputs)-1 {
				m.inputs[m.focusedField].Blur()
				m.focusedField++
				cmd := m.inputs[m.focusedField].Focus()
				return m, cmd
			} else if m.focusedField == len(m.inputs)-1 {
				// Save from last field
				return m.saveForward()
			}
		case "shift+tab":
			if m.focusedField > 0 {
				m.inputs[m.focusedField].Blur()
				m.focusedField--
				cmd := m.inputs[m.focusedField].Focus()
				return m, cmd
			}
			return m, nil
		}
	}

	// Update current focused input
	if m.focusedField >= 0 && m.focusedField < len(m.inputs) {
		var cmd tea.Cmd
		m.inputs[m.focusedField], cmd = m.inputs[m.focusedField].Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) viewAddForward() string {
	var s strings.Builder

	s.WriteString(tableHeaderStyle.Render("NEW FORWARD - " + m.currentConn.Label))
	s.WriteString("\n\n")

	// Available ports table
	s.WriteString(infoStyle.Render("Available Ports:"))
	s.WriteString("\n\n")

	if len(m.openPorts) > 0 {
		s.WriteString(fmt.Sprintf("  %-3s %-10s %-20s\n", "#", "PORT", "SERVICE"))
		s.WriteString(strings.Repeat("─", 40))
		s.WriteString("\n")

		for i, port := range m.openPorts {
			style := tableRowStyle
			prefix := "  "

			if i == m.cursor && m.focusedField == 0 {
				style = tableRowSelectedStyle
				prefix = "▶ "
			}

			line := fmt.Sprintf("%s%-3d %-10d %-20s",
				prefix, i+1, port.Port, port.ServiceName)

			s.WriteString(style.Render(line))
			s.WriteString("\n")
		}
	}

	s.WriteString("\n")

	// Forward form
	formContent := strings.Builder{}

	formContent.WriteString(formLabelStyle.Render("Remote Port:") + " ")
	formContent.WriteString(m.inputs[0].View())
	formContent.WriteString("\n\n")

	formContent.WriteString(formLabelStyle.Render("Local Host:") + "  ")
	formContent.WriteString(m.inputs[1].View())
	formContent.WriteString("\n\n")

	formContent.WriteString(formLabelStyle.Render("Local Port:") + "  ")
	formContent.WriteString(m.inputs[2].View())

	s.WriteString(formBoxStyle.Render(formContent.String()))
	s.WriteString("\n\n")

	// Buttons
	saveBtn := buttonStyle.Render(" Save ")
	if m.focusedField == len(m.inputs)-1 {
		saveBtn = buttonActiveStyle.Render(" Save ")
	}
	cancelBtn := buttonStyle.Render(" Cancel (esc) ")

	s.WriteString("  " + saveBtn + cancelBtn)
	s.WriteString("\n\n")

	// Help text
	if m.focusedField == 0 {
		s.WriteString(helpStyle.Render("  ↑↓/jk: navigate ports  │  enter: select  │  tab: next field  │  esc: cancel"))
	} else {
		s.WriteString(helpStyle.Render("  tab: next field  │  shift+tab: prev field  │  enter: save  │  esc: cancel"))
	}

	return s.String()
}

func (m *Model) saveForward() (tea.Model, tea.Cmd) {
	remotePortStr := strings.TrimSpace(m.inputs[0].Value())
	localHost := strings.TrimSpace(m.inputs[1].Value())
	localPortStr := strings.TrimSpace(m.inputs[2].Value())

	if remotePortStr == "" || localHost == "" || localPortStr == "" {
		m.err = fmt.Errorf("validation error")
		m.message = "All fields are required"
		return m, nil
	}

	var remotePort, localPort int
	fmt.Sscanf(remotePortStr, "%d", &remotePort)
	fmt.Sscanf(localPortStr, "%d", &localPort)

	if localHost == "" {
		localHost = "127.0.0.1"
	}

	// Check port availability
	availablePort, err := portscanner.FindAvailablePort(localPort)
	if err != nil {
		m.err = err
		m.message = fmt.Sprintf("Failed to find available port: %v", err)
		return m, nil
	}

	if availablePort != localPort {
		m.message = fmt.Sprintf("Port %d in use, using %d instead", localPort, availablePort)
		localPort = availablePort
	}

	// Create forward
	forwardID := fmt.Sprintf("fwd-%s-%d", m.currentConn.ID, remotePort)

	forward := models.PortForward{
		ID:           forwardID,
		ConnectionID: m.currentConn.ID,
		RemotePort:   remotePort,
		LocalHost:    localHost,
		LocalPort:    localPort,
		AutoStart:    true,
	}

	// Start the forward
	client, ok := m.activeClients[m.currentConn.ID]
	if !ok || !client.IsConnected() {
		m.err = fmt.Errorf("not connected")
		m.message = "Not connected to server"
		return m, nil
	}

	err = client.StartForward(forwardID, localHost, localPort, remotePort)
	if err != nil {
		m.err = err
		m.message = fmt.Sprintf("Failed to start forward: %v", err)
		return m, nil
	}

	// Save to config
	m.config.PortForwards = append(m.config.PortForwards, forward)
	m.storage.Save(m.config)

	m.message = fmt.Sprintf("Forward started: %s:%d -> remote:%d", localHost, localPort, remotePort)
	m.err = nil
	m.screen = ScreenConnectionDetail

	return m, nil
}

// Helper functions
func (m *Model) connectToServer() (tea.Model, tea.Cmd) {
	client := ssh.NewClient(m.currentConn)

	if err := client.Connect(); err != nil {
		m.err = err
		m.message = fmt.Sprintf("Failed to connect: %v", err)
		return m, nil
	}

	m.activeClients[m.currentConn.ID] = client
	m.message = "Connected successfully"
	m.err = nil

	return m, nil
}

func (m *Model) getForwardsForConnection(connID string) []models.PortForward {
	var forwards []models.PortForward
	for _, f := range m.config.PortForwards {
		if f.ConnectionID == connID {
			forwards = append(forwards, f)
		}
	}
	return forwards
}

func (m *Model) removeForward(forwardID string) {
	for i, f := range m.config.PortForwards {
		if f.ID == forwardID {
			m.config.PortForwards = append(
				m.config.PortForwards[:i],
				m.config.PortForwards[i+1:]...,
			)
			m.storage.Save(m.config)
			break
		}
	}
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}
