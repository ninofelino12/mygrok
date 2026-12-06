# PRD: Grok Connector (Custom MCP)

| Field | Value |
|---|---|
| Product name | grok-ok |
| Document | Product Requirements Document |
| Version | 0.1 |
| Status | Draft |
| Last updated | 2026-12-06 |
| Owner | TBD |

---

## 1. Ringkasan

**grok-ok** adalah custom connector untuk Grok berbasis **Model Context Protocol (MCP)**. Connector ini mengekspos tool (dan opsional resource/prompt) ke Grok lewat endpoint **Streamable HTTP** yang dapat dijangkau publik (HTTPS), sehingga Grok dapat memanggil tool tersebut di percakapan.

Produk ini ditujukan untuk:

- Pengembang yang ingin menghubungkan API/internal tool sendiri ke Grok
- Tim yang butuh connector di luar katalog bawaan Grok (Gmail, GitHub, Notion, dll.)

---

## 2. Latar belakang & masalah

Grok mendukung:

1. **Built-in / catalog connectors** (OAuth ke layanan populer)
2. **Custom MCP connectors** — bawa server MCP sendiri

Banyak kebutuhan (API internal, database, workflow khusus) tidak ada di katalog. Tanpa custom connector, user harus copy-paste data secara manual.

**Masalah yang diselesaikan**

- Tidak ada jalur standar untuk tool proprietary di Grok
- Server lokal (`localhost`) tidak bisa dipakai langsung; butuh public HTTPS
- Butuh kontrak yang jelas: transport, auth, schema tool, observability

---

## 3. Tujuan produk

### 3.1 Goals

| ID | Goal | Metric sukses |
|---|---|---|
| G1 | Grok dapat menemukan dan memanggil tool dari server MCP kita | Tool muncul di conversation setelah connector ditambahkan |
| G2 | Endpoint publik stabil (HTTPS, Streamable HTTP) | Latency tool call p95 < 2s (tool lokal/simple) |
| G3 | Auth dasar tersedia | Request tanpa token ditolak (401) jika auth diaktifkan |
| G4 | Deploy mudah (binary atau container) | Satu perintah run + satu URL di `grok.com/connectors` |
| G5 | Dokumentasi onboarding jelas | PRD + README memungkinkan setup < 15 menit |

### 3.2 Non-goals (v0.1)

- OAuth full provider (Dynamic Client Registration) — opsional fase 2
- Multi-tenant SaaS dengan billing
- UI admin web lengkap
- Menggantikan catalog connector resmi xAI
- Transport stdio untuk Grok (Grok remote hanya HTTP/SSE)

---

## 4. Pengguna & use case

### 4.1 Persona

| Persona | Kebutuhan |
|---|---|
| Developer individual | Prototipe tool sendiri, connect ke Grok cepat |
| Backend engineer | Expose API internal ke Grok dengan auth |
| Tim product/ops | Automasi query status, log, atau data operasional lewat chat |

### 4.2 User stories

1. Sebagai developer, saya ingin menambahkan URL server saya di **New Connector → Custom** di [grok.com/connectors](https://grok.com/connectors) agar Grok bisa memakai tool saya.
2. Sebagai developer, saya ingin mendefinisikan tool dengan schema input yang jelas agar Grok memanggil argumen dengan benar.
3. Sebagai operator, saya ingin menolak request tanpa Bearer token agar endpoint tidak terbuka publik tanpa kontrol.
4. Sebagai developer, saya ingin menjalankan server secara lokal lalu tunnel (ngrok/cloudflared) untuk uji coba sebelum deploy produksi.
5. Sebagai developer, saya ingin log request tool (nama tool, latency, error) untuk debugging.

---

## 5. Persyaratan fungsional

### 5.1 MCP server

| ID | Requirement | Priority |
|---|---|---|
| F1 | Implementasi MCP server sesuai spec yang didukung Grok | P0 |
| F2 | Transport: **Streamable HTTP** (utama); SSE opsional jika diperlukan kompatibilitas | P0 |
| F3 | Endpoint tunggal, contoh: `POST/GET https://<host>/mcp` | P0 |
| F4 | Minimal 1 tool demo (`halo` / health) + slot untuk tool domain | P0 |
| F5 | Schema input tool otomatis dari tipe (struct/tag Go atau type hint Python) | P0 |
| F6 | Response tool dalam bentuk text content MCP yang valid | P0 |
| F7 | Optional: list resources / prompts (fase 1.1) | P2 |

### 5.2 Autentikasi & keamanan

| ID | Requirement | Priority |
|---|---|---|
| S1 | Mode tanpa auth (dev) dan mode Bearer token (prod) | P0 |
| S2 | Validasi `Authorization: Bearer <token>` bila `AUTH_TOKEN` diset | P0 |
| S3 | Tolak URL private/localhost di dokumentasi (Grok tidak menerima) | P0 (docs) |
| S4 | Jangan log body sensitif / token | P1 |
| S5 | Rate limiting sederhana (opsional v0.2) | P2 |

### 5.3 Operasional

| ID | Requirement | Priority |
|---|---|---|
| O1 | Konfigurasi lewat env: `PORT`, `AUTH_TOKEN`, `LOG_LEVEL` | P0 |
| O2 | Health check HTTP terpisah opsional (`/healthz`) | P1 |
| O3 | Structured log (JSON) untuk production | P1 |
| O4 | Dockerfile + contoh `docker run` | P1 |
| O5 | Contoh tunnel: ngrok / cloudflared di README | P0 |

### 5.4 Integrasi Grok

| ID | Requirement | Priority |
|---|---|---|
| I1 | Kompatibel dengan alur: grok.com → New Connector → Custom → paste URL | P0 |
| I2 | Kompatibel dengan xAI API Remote MCP Tools (`server_url`, `server_label`) | P1 |
| I3 | Dokumentasi langkah verifikasi di chat Grok (“panggil tool halo”) | P0 |

---

## 6. Persyaratan non-fungsional

| Area | Target |
|---|---|
| Availability | Best-effort v0.1; production tergantung hosting user |
| Latency | Overhead protocol < 100ms di atas waktu eksekusi tool |
| Scalability | Single instance cukup untuk personal/small team; horizontal scale di fase berikutnya |
| Portability | Linux/macOS; container amd64/arm64 |
| Maintainability | Kode minimal, dependency resmi MCP SDK saja di v0.1 |
| Observability | Log level + request id (opsional) |

---

## 7. Keputusan teknis (usulan)

### 7.1 Stack (rekomendasi v0.1)

| Pilihan | Keputusan | Alasan |
|---|---|---|
| Bahasa | **Go** (utama) | Binary tunggal, cocok service HTTP, SDK resmi `modelcontextprotocol/go-sdk` Tier 1 |
| Alternatif | Python (`mcp` / MCPServer) | Prototipe cepat; dokumentasikan sebagai jalur sekunder |
| Transport | Streamable HTTP via `mcp.NewStreamableHTTPHandler` | Syarat Grok: Streamable HTTP atau SSE, HTTPS publik |
| Auth | Bearer token middleware | Sederhana, cocok API key Grok → server |

### 7.2 Arsitektur ringkas

```
[Grok / xAI cloud]
        |
        | HTTPS (Streamable HTTP)
        v
[Public URL / reverse proxy / tunnel]
        |
        v
[grok-ok MCP server]
  - /mcp     → MCP handler
  - /healthz → liveness (opsional)
  - tools    → domain logic
```

### 7.3 Struktur repo (usulan)

```
grok-ok/
├── PRD.md
├── README.md
├── LICENSE
├── go.mod
├── go.sum
├── cmd/server/main.go
├── internal/
│   ├── tools/          # definisi tool
│   └── auth/           # bearer middleware
├── Dockerfile
└── examples/
    └── curl-smoke.sh
```

---

## 8. Tool awal (scope v0.1)

| Tool | Deskripsi | Input | Output |
|---|---|---|---|
| `halo` | Sapaan demo untuk verifikasi connector | `nama` (string) | Teks `"Halo, {nama}"` |
| `ping` | Cek hidup server | — | `"pong"` + timestamp |

Tool domain (contoh roadmap, belum di-scope ketat):

- Query API internal
- Lookup data bisnis
- Trigger workflow

---

## 9. Alur onboarding user

1. Clone repo / unduh binary / `docker pull`
2. Set env (`PORT=8080`, opsional `AUTH_TOKEN=...`)
3. Jalankan server
4. Ekspos publik:
   - Dev: `ngrok http 8080` atau `cloudflared tunnel --url http://localhost:8080`
   - Prod: reverse proxy + TLS
5. Buka [https://grok.com/connectors](https://grok.com/connectors)
6. **New Connector → Custom** → paste `https://<public-host>/mcp`
7. Selesaikan auth bila diminta
8. Di chat Grok: minta panggil tool `halo` / `ping`

**Catatan penting:** Grok menolak `localhost`, `127.0.0.1`, dan rentang IP privat.

---

## 10. Kriteria penerimaan (Acceptance)

- [ ] Server start tanpa error dengan `go run ./cmd/server`
- [ ] `POST` MCP initialize ke `/mcp` mengembalikan `serverInfo` valid
- [ ] Tool `halo` dan `ping` ter-list dari client MCP
- [ ] Dengan `AUTH_TOKEN` diset, request tanpa Bearer ditolak
- [ ] Dengan tunnel HTTPS publik, connector bisa ditambahkan di grok.com
- [ ] Grok dapat memanggil `halo` dan menampilkan hasil di chat
- [ ] README mencakup setup, env, tunnel, dan troubleshooting

---

## 11. Roadmap

| Fase | Isi | Estimasi |
|---|---|---|
| **v0.1** | Server Go + tool demo + Bearer auth + README + Dockerfile | MVP |
| **v0.2** | Structured logging, healthz, rate limit, lebih banyak contoh tool | — |
| **v0.3** | OAuth 2.1 (jika dibutuhkan Grok OAuth flow penuh) | — |
| **v1.0** | Tool domain stabil, monitoring, versi protocol pin | — |

---

## 12. Risiko & mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Perubahan spec MCP / Grok transport | Connector putus | Pin versi SDK; tes smoke rutin |
| Tunnel URL berubah (free tier) | Connector harus di-update | Pakai domain tetap / tunnel berbayar di prod |
| Auth lemah (token di URL/log) | Kebocoran akses | Env only; jangan commit secret; rotate token |
| Tool schema ambigu | Grok salah argumen | Deskripsi tool + jsonschema tag yang jelas |
| Latency tool domain tinggi | UX chat buruk | Timeout jelas; async job di fase lanjut |

---

## 13. Referensi

- Grok Connectors: https://docs.x.ai/docs/grok/connectors  
- Custom MCP tunneling: https://docs.x.ai/docs/grok/connectors/custom-mcp-tunneling  
- Remote MCP Tools (API): https://docs.x.ai/docs/guides/tools/remote-mcp-tools  
- Go MCP SDK: https://github.com/modelcontextprotocol/go-sdk  
- Python MCP SDK: https://github.com/modelcontextprotocol/python-sdk  
- MCP specification: https://modelcontextprotocol.io  

---

## 14. Keputusan terbuka

1. Bahasa utama tetap Go, atau dual Go + Python sample?
2. Apakah v0.1 perlu multi-tool domain konkret (sebut API mana)?
3. Apakah repo publik (`grok-ok`) MIT / Apache-2.0?
4. Apakah butuh CI (GitHub Actions) smoke test di MVP?

---

*Dokumen ini hidup; perbarui saat scope tool domain dan auth final ditentukan.*
