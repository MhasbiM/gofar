# Changelog

## [1.2.0] - 2024-10-31

### 🔐 Security Enhancements - Machine-Specific Encryption
- **Enhanced Machine Key**: Encryption now uses real machine ID (hostname, username, home dir, OS, arch)
- **Stronger Binding**: Keys are truly unique per machine using SHA-256 hash of system components
- **44-byte Base64 Key**: Consistent key length with strong entropy
- **Cross-Machine Protection**: Data encrypted on one machine cannot be decrypted on another
- **Automatic Fallback**: If system info unavailable, uses secure default key

**Machine Key Components:**
```
Hostname + Username + HomeDir + OS (darwin/linux/windows) + Arch (amd64/arm64)
  ↓ SHA-256 Hash
  ↓ Base64 Encoding
44-byte unique key per machine
```

### 🐛 Bug Fixes
- **Form Navigation**: Fixed tab/shift+tab navigation in Add Forward form
- **Port Selection**: Enter key now properly advances to next field after selecting port
- **Focus Management**: All input fields now receive proper focus/blur
- **Context-Aware Help**: Help text changes based on current field (port list vs form fields)

### 🎨 UI Improvements
- **Better Help Text**: Dynamic help based on focused field
- **Smooth Navigation**: Up/down arrows only work in port list, not in form fields
- **Enter Key**: Works consistently - select port or save based on context

---

## [1.1.0] - 2024-10-30

### 🔐 Security Enhancements
- **AES-256-GCM Encryption**: All sensitive data (host, username, password) now encrypted at rest
- **Secure Storage**: Config file permissions set to 0600 (owner read/write only)
- **Machine-bound Keys**: Encryption keys derived from machine-specific data (basic implementation)
- **Transparent Encryption**: Automatic encryption on save, decryption on load
- **Selective Encryption**: Labels remain unencrypted for easy identification

### ⚡ Performance Improvements
- **Concurrent Port Scanning**: Up to 10 ports scanned simultaneously with goroutines
- **Timeout Protection**: 2-second context timeout prevents hanging operations
- **Optimized Port List**: Reduced from 25 to 12 most common ports for faster scanning
- **Semaphore Control**: Limits concurrent operations to prevent resource exhaustion

### 🎨 UI Enhancements
- **Blue Theme**: Modern blue color scheme (#0EA5E9 primary, #3B82F6 secondary)
- **Animated Spinners**: Interactive loading indicators during operations
- **Better Feedback**: Visual cues for all user actions
- **Smooth Transitions**: Professional screen transitions
- **Status Colors**: Green for success, blue for info, red for errors

### 📦 Technical Details

#### New Package Structure
```
pkg/crypto/
  - crypto.go (AES encryption utilities)

Updated Files:
  - internal/models/models.go (Encrypt/Decrypt methods)
  - internal/storage/storage.go (Encryption integration)
  - pkg/portscanner/scanner.go (Concurrent scanning)
  - internal/ui/ui.go (Spinner + blue theme)
```

#### Dependencies Added
- `github.com/charmbracelet/bubbles/spinner` - Animated loading indicators
- `golang.org/x/crypto/ssh` - SSH operations (already present)

### 🐛 Bug Fixes
- Fixed slow port scanning (sequential → concurrent)
- Fixed hanging port checks (added timeout)
- Fixed excessive port scanning (25 → 12 ports)

---

## [1.0.0] - 2024-10-29

### 🚀 Initial Release

#### Core Features
- SSH connection management with persistent storage
- Local and remote port forwarding
- Auto-start saved forwards on app launch
- Smart port conflict detection and resolution
- Port scanning through SSH tunnel

#### User Interface
- Enterprise-style table-based interface
- Form-based inputs for connections and forwards
- Real-time connection and forward status
- Keyboard-driven navigation (vim-style)
- Help text and status messages

#### Architecture
```
cmd/gofar/        - Application entry point
internal/
  models/         - Data structures
  ssh/            - SSH client wrapper
  storage/        - JSON persistence
  ui/             - Bubble Tea TUI
pkg/
  portscanner/    - Port scanning utilities
```

#### Platform Support
- Linux (tested)
- macOS (tested)
- Windows (cross-platform compatible)

### 📚 Documentation
- README.md - Project overview and features
- QUICKSTART.md - Step-by-step guide
- Inline code documentation

---

## Version History

| Version | Date       | Description                          |
|---------|------------|--------------------------------------|
| 1.1.0   | 2024-10-30 | Security + Performance + UI          |
| 1.0.0   | 2024-10-29 | Initial MVP Release                  |

---

## Upgrade Notes

### From 1.0.0 to 1.1.0

**⚠️ Breaking Changes:**
- Config file format changed (encryption added)
- Existing `~/.gofar.json` needs migration

**Migration Steps:**
1. Backup existing config: `cp ~/.gofar.json ~/.gofar.json.backup`
2. Run new version - it will automatically encrypt the data
3. Verify connections work
4. Delete backup if everything works

**What gets encrypted:**
- ✅ Host
- ✅ Username  
- ✅ Password
- ❌ Label (stays plain text)
- ❌ Port number (stays plain number)

**New Features Available:**
- Faster port scanning (concurrent)
- Animated loading indicators
- Blue color scheme
- Better security (encrypted credentials)

---

## Future Roadmap

### Version 1.2.0 (Planned)
- [ ] SSH key authentication support
- [ ] Multiple connection profiles
- [ ] Import/export configuration
- [ ] Connection groups/tags
- [ ] Search/filter connections

### Version 1.3.0 (Planned)
- [ ] Dynamic port forwarding (SOCKS proxy)
- [ ] Reverse tunneling support
- [ ] Connection health monitoring
- [ ] Bandwidth usage statistics
- [ ] Log viewing

### Version 2.0.0 (Planned)
- [ ] Web dashboard (optional)
- [ ] Remote control API
- [ ] Team sharing (encrypted)
- [ ] Connection templates
- [ ] Automated testing

---

**Contributions welcome!** 🎉
