# GoFar

SSH Port Forwarding Manager dengan interface TUI enterprise-style. Manage koneksi SSH dan port forwarding dengan mudah lewat table-based interface.

## ✨ Features

### Core Features
- **SSH Connection Management**: Store and manage multiple SSH connections with secure encrypted credentials
- **Port Forwarding**: Create and manage local/remote port forwards through SSH tunnels
- **Auto-Start**: Automatically reconnect and restore forwards on application startup
- **Smart Port Handling**: Detect and handle port conflicts intelligently
- **Concurrent Port Scanning**: Fast port scanning with goroutines and timeout protection

### Security
- **AES-256-GCM Encryption**: All sensitive data (host, username, password) encrypted at rest
- **Secure Storage**: Credentials stored with 0600 permissions
- **Machine-bound Keys**: Encryption keys derived from hostname, username, home directory, OS, and architecture - unique per machine
- **SHA-256 Hashing**: Machine ID components hashed for consistent 44-byte base64 key

### User Experience
- **Enterprise-Style UI**: Professional table-based interface with Bubble Tea
- **Interactive Elements**: Animated spinners and progress indicators
- **Blue Theme**: Modern blue color scheme for better readability
- **Form-based Inputs**: Easy-to-use forms for adding connections and forwards
- **Real-time Status**: See connection and forward status at a glance

## Install

```bash
git clone https://github.com/MhasbiM/gofar.git
cd gofar
make build
```

Atau:
```bash
go build -o gofar ./cmd/gofar
```

## Cara Pakai

```bash
./gofar
```

### Flow Aplikasi

**1. Main Screen - Connection List**
- View semua koneksi dalam table format
- Status: Active/Idle
- `n` untuk add koneksi baru
- `Enter` untuk manage forwards
- `d` untuk delete

**2. Add Connection**
- Form input dengan label jelas
- Host, port, username, password
- Tab untuk next field
- Enter untuk save

**3. Connection Detail & Forwards**
- Info koneksi di atas
- Table active forwards di bawah
- `c` untuk connect ke server
- `n` untuk add forward baru
- `d` untuk delete forward
- `r` untuk restart forward

**4. Add Forward**
- Table port terbuka dari server
- Select port dari list
- Set local host & port
- Auto-save dan start

### Keyboard Shortcuts

**Global**
- `q` - quit (di main screen)
- `Ctrl+C` - force quit
- `Esc` - back/cancel

**Navigation**
- `↑↓` atau `j/k` - navigate table
- `Enter` - select/confirm
- `Tab` - next field (di form)
- `Shift+Tab` - previous field

**Actions**
- `n` - new (connection/forward)
- `c` - connect to server
- `d` - delete
- `r` - restart forward

## File Konfigurasi

Lokasi: `~/.config/gofar/gofar-config.json`

Format JSON menyimpan:
- Connections (label, host, port, credentials)
- Port forwards (local/remote mapping)

Forwards dengan `auto_start: true` otomatis jalan pas app start.

## Build Multi-Platform

```bash
make build-all
```

Output di folder `build/`:
- Linux (amd64, arm64)
- macOS (Intel, Apple Silicon)
- Windows (amd64)

## Tips

- Koneksi bisa punya multiple forwards
- Forward jalan selama app running
- Esc untuk disconnect otomatis
- Port conflict? App cari port lain dan kasih tau

## Security Note

✅ **All credentials are encrypted!**

Your SSH passwords and sensitive connection data are protected with:
- **AES-256-GCM encryption** - Military-grade security
- **Machine-bound keys** - Encryption key unique to your machine (based on hostname, username, home dir, OS, architecture)
- **Secure storage** - Config file stored with 0600 permissions (owner read/write only)

**Key Components:**
```
Machine ID = Hostname | Username | HomeDir | OS | Arch
Encryption Key = SHA256(Machine ID) → Base64 (44 bytes)
```

**What's encrypted:**
- ✅ SSH Host
- ✅ SSH Username
- ✅ SSH Password
- ❌ Connection Label (stays plain text for easy identification)
- ❌ Port numbers

**Security Properties:**
- Cannot decrypt on different machines
- Cannot decrypt by other users
- Automatic encryption on save
- Automatic decryption on load
- No password prompts needed

## Tech Stack

- Go 1.23+
- Bubble Tea - TUI framework
- Lip Gloss - styling
- x/crypto - SSH client

## License

MIT
