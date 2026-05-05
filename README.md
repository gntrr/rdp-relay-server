# RDP Relay Server

RDP Relay Server adalah server penghubung (*relay*) berbasis **WebSocket** yang ditulis menggunakan **Go**. Server ini berfungsi sebagai jembatan antara **Agent** (PC kasir di toko) dan **Client** (IT Support) untuk keperluan remote desktop tanpa memerlukan IP publik di sisi toko.

---

## Daftar Isi

- [Arsitektur](#arsitektur)
- [Alur Kerja](#alur-kerja)
- [Struktur Proyek](#struktur-proyek)
- [Protokol Pesan](#protokol-pesan)
- [Prasyarat](#prasyarat)
- [Cara Menjalankan (Pertama Kali)](#cara-menjalankan-pertama-kali)
- [Konfigurasi](#konfigurasi)
- [Contoh Penggunaan WebSocket](#contoh-penggunaan-websocket)
- [Catatan Keamanan](#catatan-keamanan)

---

## Arsitektur

```
+------------------+        WebSocket        +-------------------+        WebSocket        +------------------+
|   Agent          | <---------------------> |   Relay Server    | <---------------------> |   Client         |
|  (PC Kasir Toko) |    /agent endpoint      |   (Proyek ini)    |    /client endpoint     | (IT Support)     |
+------------------+                         +-------------------+                         +------------------+
                                                      |
                                              Bridge RDP via
                                              Port Dinamis (9000-9100)
```

- **Agent**: Aplikasi yang berjalan di PC kasir setiap toko. Mendaftarkan diri ke relay menggunakan `store_id` dan `token`.
- **Client**: Aplikasi yang digunakan IT Support untuk melihat daftar toko online dan meminta koneksi remote.
- **Relay Server**: Server ini. Menjadi perantara dan membuka tunnel RDP antara kedua pihak.

---

## Alur Kerja

```
Agent (Kasir)                  Relay Server                   Client (IT Support)
     |                              |                                |
     |--- WebSocket /agent -------> |                                |
     |--- register (store_id+token) |                                |
     |                              |                                |
     |                              | <-- WebSocket /client ---------|
     |                              | <-- identify (client_name) ----|
     |                              |--- store_list (toko online) -->|
     |                              |                                |
     |                              | <-- request_remote (store_id) -|
     |<-- remote_request (session) -|                                |
     |                              |                                |
     |--- remote_response (accept) >|                                |
     |                              |--- remote_result (port RDP) -->|
     |                              |                                |
     |<===== Tunnel RDP via WebSocket (port dinamis 9000-9100) =====>|
     |                              |                                |
```

1. Agent terhubung ke `/agent` dan mendaftar dengan `store_id` + `token`.
2. Client (IT Support) terhubung ke `/client` dan menerima daftar toko yang sedang online.
3. Client memilih toko dan mengirim permintaan `request_remote`.
4. Relay meneruskan permintaan ke Agent → operator kasir **menerima atau menolak**.
5. Jika diterima, relay membuka port dinamis (9000–9100) dan menjembatani traffic RDP melalui WebSocket tunnel.

---

## Struktur Proyek

```
rdp-relay-server/
├── main.go       # Entry point, setup HTTP routing dan WebSocket upgrader
├── hub.go        # Manajemen agent dan session yang aktif (thread-safe)
├── agent.go      # Logika koneksi dan komunikasi dengan Agent (PC kasir)
├── client.go     # Logika koneksi dan komunikasi dengan Client (IT Support)
├── session.go    # Manajemen sesi dan bridge RDP via WebSocket tunnel
├── message.go    # Definisi tipe dan struktur pesan (protokol komunikasi)
├── auth.go       # Autentikasi token agent dari environment variable
├── go.mod        # Go module definition
└── go.sum        # Checksum dependencies
```

---

## Protokol Pesan

Semua pesan dikirim dalam format **JSON** melalui WebSocket.

### Struktur Pesan

| Field        | Tipe     | Keterangan                                      |
|--------------|----------|-------------------------------------------------|
| `type`       | string   | Tipe pesan (lihat tabel di bawah)               |
| `store_id`   | string   | ID toko (digunakan saat register / request)     |
| `token`      | string   | Token autentikasi agent                         |
| `client_name`| string   | Nama IT Support yang terhubung                  |
| `session_id` | string   | UUID sesi remote yang aktif                     |
| `requester`  | string   | Nama client yang request remote                 |
| `accepted`   | bool     | Hasil accept/reject dari agent                  |
| `rdp_port`   | int      | Port dinamis yang dibuka untuk koneksi RDP      |
| `stores`     | array    | Daftar toko yang online                         |
| `data`       | []byte   | Raw bytes data tunnel RDP                       |

### Tipe Pesan

| Tipe                | Arah                  | Keterangan                                    |
|---------------------|-----------------------|-----------------------------------------------|
| `register`          | Agent → Relay         | Mendaftarkan agent dengan store_id dan token  |
| `remote_response`   | Agent → Relay         | Respon accept/reject dari operator kasir      |
| `pong`              | Agent → Relay         | Heartbeat balasan                             |
| `request_remote`    | Client → Relay        | Permintaan remote ke toko tertentu            |
| `ping`              | Client → Relay        | Heartbeat                                     |
| `remote_request`    | Relay → Agent         | Notifikasi ada permintaan remote masuk        |
| `remote_result`     | Relay → Client        | Hasil permintaan remote (accepted + rdp_port) |
| `store_list`        | Relay → Client        | Daftar toko yang sedang online                |
| `tunnel_data`       | Relay ↔ Agent/Client  | Raw TCP bytes untuk tunnel RDP                |
| `tunnel_close`      | Relay ↔ Agent/Client  | Notifikasi penutupan tunnel                   |

---

## Prasyarat

Pastikan sudah menginstall:

- **Go** versi `1.21` atau lebih baru
  - Cek: `go version`
  - Download: [https://go.dev/dl](https://go.dev/dl)
- **Git** (untuk clone repo)

---

## Cara Menjalankan (Pertama Kali)

### 1. Clone Repository

```bash
git clone <url-repository>
cd rdp-relay-server
```

### 2. Install Dependencies

```bash
go mod tidy
```

Perintah ini akan mengunduh semua dependencies yang diperlukan (`gorilla/websocket`, `google/uuid`).

### 3. Set Environment Variable untuk Token

Server menggunakan autentikasi berbasis token. Token dikonfigurasi melalui environment variable `STORE_TOKENS` dengan format:

```
STORE_TOKENS=store-id-1:token1,store-id-2:token2
```

**Contoh (Linux/macOS):**

```bash
export STORE_TOKENS="store-bdg-01:rahasia123,store-jkt-01:rahasia456"
```

**Contoh (Windows CMD):**

```cmd
set STORE_TOKENS=store-bdg-01:rahasia123,store-jkt-01:rahasia456
```

**Contoh (Windows PowerShell):**

```powershell
$env:STORE_TOKENS = "store-bdg-01:rahasia123,store-jkt-01:rahasia456"
```

> ⚠️ **Penting**: Jika `STORE_TOKENS` tidak di-set, **semua agent akan ditolak** karena token tidak akan match.

### 4. Jalankan Server

```bash
go run .
```

Atau, build dulu lalu jalankan binary-nya:

```bash
go build -o relay-server .
./relay-server
```

Server akan berjalan di port **`:8080`**.

Output yang diharapkan:

```
2024/01/01 00:00:00 Relay server started on :8080
```

### 5. Verifikasi Server Berjalan

Coba akses endpoint berikut di browser atau curl:

```bash
curl -i http://localhost:8080/agent
```

Harusnya mendapat response `400 Bad Request` (karena butuh WebSocket upgrade), yang berarti server sudah berjalan dengan benar.

---

## Konfigurasi

| Environment Variable | Default | Keterangan                                                                 |
|----------------------|---------|----------------------------------------------------------------------------|
| `STORE_TOKENS`       | *(kosong)* | Daftar token agent. Format: `store_id:token,store_id:token`             |

### Port yang Digunakan

| Port        | Keterangan                                              |
|-------------|---------------------------------------------------------|
| `8080`      | Port utama server (WebSocket endpoint)                  |
| `9000-9100` | Port dinamis untuk tunnel RDP per sesi                  |

---

## Contoh Penggunaan WebSocket

### Agent (PC Kasir) — Mendaftar ke Relay

Kirim pesan pertama setelah WebSocket connect ke `ws://localhost:8080/agent`:

```json
{
  "type": "register",
  "store_id": "store-bdg-01",
  "token": "rahasia123"
}
```

Setelah terdaftar, agent menunggu pesan `remote_request` dan merespons dengan:

```json
{
  "type": "remote_response",
  "session_id": "<uuid-session>",
  "accepted": true
}
```

---

### Client (IT Support) — Terhubung ke Relay

Kirim pesan pertama setelah WebSocket connect ke `ws://localhost:8080/client`:

```json
{
  "client_name": "John IT Support"
}
```

Server akan langsung membalas dengan daftar toko online:

```json
{
  "type": "store_list",
  "stores": [
    { "store_id": "store-bdg-01", "online": true }
  ]
}
```

Untuk meminta remote ke toko tertentu:

```json
{
  "type": "request_remote",
  "store_id": "store-bdg-01"
}
```

Jika diterima, server membalas dengan port RDP:

```json
{
  "type": "remote_result",
  "session_id": "<uuid-session>",
  "accepted": true,
  "rdp_port": 9000
}
```

IT Support kemudian bisa konek via RDP client ke `<ip-relay-server>:9000`.

---

## Catatan Keamanan

> ⚠️ Proyek ini masih dalam tahap pengembangan. Beberapa hal perlu diperhatikan sebelum digunakan di production:

1. **Validasi Origin WebSocket** — Saat ini semua origin diizinkan (`CheckOrigin` return `true`). Batasi sesuai domain yang diizinkan di production.
2. **Token Management** — Token saat ini berupa plain text di environment variable. Pertimbangkan menggunakan secret manager atau hashing.
3. **TLS/HTTPS** — Jalankan server di belakang reverse proxy (seperti Nginx) dengan SSL/TLS aktif agar komunikasi WebSocket terenkripsi (`wss://`).
4. **Timeout Session** — Belum ada timeout untuk menunggu response agent (`remote_response`). Tambahkan `context` dengan deadline agar tidak ada goroutine yang menggantung selamanya.
5. **Rate Limiting** — Belum ada pembatasan jumlah koneksi atau request per client.
