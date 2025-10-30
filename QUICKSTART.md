# GoFar Quick Start# Quick Start# Quick Start



## Installation



```bash## Install & Run## Install

git clone https://github.com/MhasbiM/gofar.git

cd gofar

go build -o bin/gofar cmd/gofar/main.go

./bin/gofar```bash```bash

```

git clone https://github.com/MhasbiM/gofar.gitgit clone https://github.com/MhasbiM/gofar.git

## 🎯 Quick Navigation

cd gofarcd gofar

### Main Menu (Connection List)

- `↑/k` or `↓/j`: Navigate between connectionsgo build -o gofar ./cmd/gofargo build -o gofar ./cmd/gofar

- `enter`: View connection details

- `a`: Add new SSH connection./gofar```

- `d`: Delete selected connection

- `t`: Toggle connection (connect/disconnect)```

- `q`: Quit application

## Pakai

### Add Connection Form

- `tab` or `shift+tab`: Move between fields## Walkthrough

- `enter`: Save connection

- `esc`: Cancel and return```bash



### Connection Details### 1. Connection List (Main Screen)./gofar

- `↑/k` or `↓/j`: Navigate between forwards

- `a`: Add new port forward (starts port scanning)```

- `d`: Delete selected forward

- `t`: Toggle forward (start/stop)Pas pertama kali buka, kamu lihat table kosong.

- `esc`: Return to main menu

### Step by Step

### Port Scanning

- **Animated spinner** shows scanning progress```

- **Concurrent scanning** - fast with timeout protection

- `esc`: Cancel scanning┌─────────────────────────────────┐**1. Tambah Koneksi SSH**



### Add Forward Form│ # │ LABEL │ HOST │ USERNAME │ STATUS │- Tekan `1` (Manage Connections)

- `↑/k` or `↓/j`: Navigate available ports

- `tab` or `shift+tab`: Move between form fields├─────────────────────────────────┤- Tekan `a` (add)

- `enter`: Save forward

- `esc`: Cancel and return│   No connections yet...         │- Isi form SSH:



## 🔐 Security Features└─────────────────────────────────┘  - Label: nama koneksi (misal: "My Server")



- **Encryption**: All credentials (host, username, password) encrypted with AES-256-GCM  - Host: IP atau domain

- **Secure Storage**: Config file (`~/.gofar.json`) stored with 0600 permissions

- **Labels**: Connection labels remain unencrypted for easy identificationn: new  │  q: quit  - Port: 22 (default SSH)

- **Auto-encryption**: Transparent encryption/decryption on save/load

```  - Username: user SSH kamu

## Step by Step Walkthrough

  - Password: password SSH

### 1. Add SSH Connection

```Press `n` untuk add koneksi baru.- Enter untuk save

Press 'a' to add new connection



┌── NEW CONNECTION ──────────────┐

│ Label:     My Server           │### 2. Add Connection Form**2. Connect ke Server**

│ Host:      192.168.1.100       │

│ Port:      22                  │- Pakai arrow keys untuk pilih koneksi

│ Username:  admin               │

│ Password:  ********            │```- Enter untuk connect

└────────────────────────────────┘

┌── NEW CONNECTION ──────────────┐- Tunggu scan port selesai

Press Enter to save

```│ Label:     My Server           │



### 2. Connect to Server│ Host:      192.168.1.100       │**3. Forward Port**

```

Select connection with ↑↓│ Port:      22                  │- Pilih port dari list (misal port 8080 untuk web app)

Press 't' to connect

│ Username:  root                │- Enter

┌── CONNECTION: My Server ───────┐

│ Host:     192.168.1.100:22     ││ Password:  ********            │- Atur local port (bisa sama atau beda)

│ Username: admin                │

│ Status:   ● Connected          │└────────────────────────────────┘- Enter lagi, forward langsung jalan!

└────────────────────────────────┘

```



### 3. Add Port Forward[Save] [Cancel]**4. Akses Service**

```

Press 'a' to add forward``````bash

Wait for port scanning...

# Misal forward port 8080

  ◒ Scanning remote ports...

  - Isi semua fieldcurl http://localhost:8080

  This may take a few seconds

  - Tab untuk next field# atau buka di browser

  Press ESC to cancel

```- Enter untuk save```



### 4. Select Port

```

Available Ports:### 3. Connection List (With Data)## Contoh Use Case



┌────────────────────────┐

│ # │ PORT │ SERVICE     │

├────────────────────────┤```### Forward Web Application

│▶1 │ 22   │ SSH         │

│ 2 │ 80   │ HTTP        │┌────────────────────────────────────────────┐Server remote jalan web app di port 3000:

│ 3 │ 3306 │ MySQL       │

│ 4 │ 5432 │ PostgreSQL  ││ # │ LABEL      │ HOST           │ STATUS  │1. Connect ke server

└────────────────────────┘

├────────────────────────────────────────────┤2. Pilih port 3000

Select port and press Enter

```│▶1 │ My Server  │ 192.168.1.100:22│ ○ Idle │3. Set local port 3000



### 5. Configure Forward│ 2 │ Dev Server │ localhost:2222  │ ○ Idle │4. Buka browser: `http://localhost:3000`

```

┌── FORWARD SETUP ───────┐└────────────────────────────────────────────┘

│ Remote Port: 3306      │

│ Local Host:  127.0.0.1 │### Forward Database

│ Local Port:  3306      │

└────────────────────────┘enter: manage  │  n: new  │  d: deletePostgreSQL di server port 5432:



Press Enter to save```1. Connect ke server

```

2. Pilih port 5432

### 6. Forward Active

```Arrow keys atau `j/k` untuk navigate.3. Set local port 5432

┌── ACTIVE FORWARDS ─────────────┐

│ # │ LOCAL          │ REMOTE     │ STATUS   │Press `Enter` untuk manage forwards.4. Connect database client ke `localhost:5432`

├────────────────────────────────────────────┤

│▶1 │ 127.0.0.1:3306 │ remote:3306│ ● Running│

└────────────────────────────────────────────┘

### 4. Connection Detail## Keyboard Shortcuts

Now access via: localhost:3306

```



## 💡 Use Cases``````



### Forward Web Application┌── CONNECTION: My Server ───────┐q           - Quit

Server runs web app on port 3000:

1. Connect to server│ Host:     192.168.1.100:22     │Esc         - Back

2. Add forward: 3000 → 3000

3. Access: `http://localhost:3000`│ Username: root                 │↑↓ / j/k    - Navigate



### Forward Database│ Status:   ○ Disconnected       │Enter       - Select

PostgreSQL on port 5432:

1. Connect to server└────────────────────────────────┘a           - Add

2. Add forward: 5432 → 5432

3. Connect DB client to `localhost:5432`d           - Delete



### Multiple Forwards┌── ACTIVE FORWARDS ─────────────┐Tab         - Next field

Add multiple forwards simultaneously:

```│ No forwards yet...             │```

Port 22   → 2222 (SSH)

Port 80   → 8080 (Web)└────────────────────────────────┘

Port 3306 → 3306 (MySQL)

Port 5432 → 5432 (PostgreSQL)## Tips

```

c: connect  │  esc: back

## 🎨 UI Features

```- Forward yang disimpan otomatis jalan pas run lagi

### Blue Theme

- **Primary**: Sky Blue (#0EA5E9)- Kalau port conflict, app otomatis cari port lain

- **Secondary**: Blue (#3B82F6)

- **Accent**: Light Blue (#60A5FA)Press `c` untuk connect.- Bisa forward multiple ports sekaligus

- **Success**: Green (#10B981)

- **Danger**: Red (#EF4444)- Pakai `j/k` buat navigasi lebih cepat (vim style)



### Interactive Elements### 5. Connected State

- Animated spinners during operations

- Real-time status updates## Troubleshooting

- Smooth transitions between screens

- Visual feedback for all actions```



### Table View┌── CONNECTION: My Server ───────┐**"Connection refused"**

- Clean, organized data presentation

- Easy navigation with keyboard│ Host:     192.168.1.100:22     │- Cek SSH server running

- Status indicators (● active, ○ inactive)

- Highlighted selection│ Username: root                 │- Cek firewall



## ⚡ Performance│ Status:   ● Connected          │- Verifikasi credential



### Fast Port Scanning└────────────────────────────────┘

- **Concurrent**: Up to 10 ports scanned simultaneously

- **Timeout**: 2-second limit per port**"Port in use"**

- **Smart**: Only scans common ports (22, 80, 443, etc.)

┌── ACTIVE FORWARDS ─────────────┐- App otomatis cari port lain

### Auto-Start

- Saved forwards start automatically on app launch│ # │ LOCAL          │ REMOTE     │ STATUS   │- Liat notifikasi untuk port baru

- Smart reconnection handling

- Port conflict resolution├────────────────────────────────────────────┤



## 🔧 Troubleshooting│▶1 │ 127.0.0.1:3306 │ remote:3306│ ● Running│**"Permission denied"**



### Connection Failed│ 2 │ 127.0.0.1:8080 │ remote:8080│ ● Running│- Wrong username/password

```

✗ Failed to connect: connection refused└────────────────────────────────────────────┘- Atau perlu sudo untuk port < 1024

```

**Solutions:**

- Check SSH server is running

- Verify firewall allows port 22n: new forward  │  d: delete  │  r: restart## Config File

- Confirm credentials are correct

```

### Port in Use

```Lokasi: `~/.config/gofar/gofar-config.json`

✓ Port 3306 in use, using 3307 instead

```Press `n` untuk add forward baru.

**Note:** App automatically finds available port

Bisa diedit manual kalau perlu.

### Permission Denied

```### 6. Scanning Ports

✗ Failed to start forward: permission denied

```---

**Solutions:**

- Check SSH user has permissions```

- For ports < 1024, may need sudo

⟳ Scanning remote ports...Itu aja! Simple kan? �

### Scanning Timeout

```

✗ Failed to scan ports: context deadline exceededPlease wait...

``````

**Solutions:**

- Server may be slow to respondApp auto-scan port terbuka di server.

- Check network connection

- Try manual port entry### 7. Add Forward



## 📁 Config File```

Available Ports:

Location: `~/.gofar.json`

┌────────────────────────┐

**Structure:**│ # │ PORT │ SERVICE     │

```json├────────────────────────┤

{│▶1 │ 22   │ SSH         │

  "connections": [│ 2 │ 80   │ HTTP        │

    {│ 3 │ 3306 │ MySQL       │

      "id": "uuid",│ 4 │ 8080 │ HTTP Alt    │

      "label": "My Server",└────────────────────────┘

      "host": "base64-encrypted-data",

      "port": 22,┌── FORWARD SETUP ───────┐

      "username": "base64-encrypted-data",│ Remote Port: 3306      │

      "password": "base64-encrypted-data",│ Local Host:  127.0.0.1 │

      "forwards": [...]│ Local Port:  3306      │

    }└────────────────────────┘

  ]

}[Save] [Cancel]

``````



**Notes:**- Select port dari list (enter)

- Host, username, password are encrypted- Atau input manual

- Labels remain plain text- Tab untuk edit field lain

- Permissions: 0600 (owner read/write only)- Enter/Tab di field terakhir untuk save



## 🚀 Pro Tips## Quick Commands



1. **Vim Keys**: Use `j/k` instead of arrows (faster!)```

2. **Quick Navigation**: `Esc` always returns to previous screenMain Screen:

3. **Multiple Forwards**: No limit, add as many as needed  n       - new connection

4. **Port Conflicts**: App handles automatically  enter   - manage forwards

5. **Persistent State**: All forwards saved and auto-restored  d       - delete connection

  ↑↓/jk   - navigate

## 📊 Keyboard Reference  q       - quit



```Connection Detail:

Global:  c       - connect

  ctrl+c  - Quit immediately  n       - new forward

  q       - Quit (from main screen)  d       - delete forward

  esc     - Back/Cancel  r       - restart forward

  esc     - disconnect & back

Navigation:

  ↑ / k   - Move upForms:

  ↓ / j   - Move down  tab     - next field

  enter   - Select/Confirm  shift+tab - prev field

  enter   - save

Actions:  esc     - cancel

  a       - Add new```

  d       - Delete

  t       - Toggle (connect/disconnect)## Flow Diagram

  

Forms:```

  tab       - Next fieldConnection List

  shift+tab - Previous field     ↓ (n)

  enter     - Save  Add Connection

  esc       - Cancel     ↓ (save)

```Connection List

     ↓ (enter)

---Connection Detail

     ↓ (c)

**Happy Forwarding! 🚀**  [Connected]

     ↓ (n)
  Scanning Ports
     ↓
  Add Forward
     ↓ (save)
Connection Detail
  [Forward Active]
```

## Tips

- **Multiple forwards**: Bisa add banyak forwards per koneksi
- **Auto-start**: Forward otomatis jalan pas app start
- **Port conflict**: App otomatis cari port alternatif
- **Disconnect**: Esc di detail screen = disconnect + back
- **Delete forward**: Forward stop otomatis

## Troubleshooting

**Can't connect**
```
✗ Failed to connect: connection refused
```
→ Cek host/port/firewall/credentials

**Port in use**
```
✓ Port 3306 in use, using 3307 instead
```
→ App auto-handle, cek notif untuk port baru

**Not connected**
```
✗ Not connected to server
```
→ Press `c` dulu untuk connect sebelum add forward

---

Gampang kan? 😎
