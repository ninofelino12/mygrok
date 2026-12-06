# grok-ok — Custom MCP Connector untuk Grok

Server MCP berbasis Go dengan transport **Streamable HTTP**. Grok dapat menemukan dan memanggil dua tool demo, `halo` dan `ping`, melalui endpoint publik HTTPS. Server berjalan stateless agar cocok untuk deployment yang tidak menjamin sticky sessions.

## Endpoint dan tools

- `POST /mcp` — endpoint MCP Streamable HTTP.
- `GET /healthz` — liveness check sederhana.
- `halo` menerima `nama` (string) dan mengembalikan teks `Halo, {nama}`.
- `ping` mengembalikan `pong` dengan timestamp UTC.

Input schema tools dibuat otomatis dari struct Go menggunakan tag `jsonschema` pada SDK resmi Go MCP. Body MCP dibatasi 1 MiB. Log JSON mencatat nama tool, status HTTP, dan durasi, tetapi tidak mencatat body atau token.

## Konfigurasi

| Variabel | Wajib | Fungsi |
|---|---|---|
| `PORT` | Tidak | Port HTTP; default `3000` lokal dan `8080` pada Docker. Vercel memasok nilainya sendiri. |
| `AUTH_TOKEN` | Tidak | Jika diisi, setiap request ke `/mcp` wajib memakai `Authorization: Bearer <AUTH_TOKEN>`. Kosong berarti tanpa auth untuk pengembangan. |
| `LOG_LEVEL` | Tidak | `debug`, `info` (default), `warn`, atau `error`; output berformat JSON. |

Jangan masukkan `AUTH_TOKEN` ke URL, source code, image/container, atau log. Untuk lingkungan publik, buat token acak dan atur lewat secret/environment variables di platform hosting.

## Jalankan lokal

```bash
export AUTH_TOKEN="$(openssl rand -hex 32)" # opsional; hapus baris ini untuk mode dev tanpa auth
export LOG_LEVEL=info
go run ./cmd/server
```

Liveness: `curl http://localhost:3000/healthz`.

Untuk uji MCP dengan auth:

```bash
curl -i https://HOST/mcp \
  -H "Authorization: Bearer $AUTH_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"curl-smoke","version":"0.1.0"}}}'
```

SDK MCP resmi menangani lifecycle JSON-RPC, validasi input schema, dan encoding konten text. `go test ./...` dan `go build ./...` menjalankan pemeriksaan lokal.

## Deploy ke Vercel

Repo ini menggunakan Go HTTP server runtime Vercel. `go.mod` berada di root dan entrypoint produksi ada di `cmd/server/main.go`; server mendengarkan pada environment variable `PORT` dari platform.

1. Impor repository `ninofelino12/mygrok` di Vercel.
2. Pastikan Framework Preset **Go** dipilih.
3. Tambahkan `AUTH_TOKEN` sebagai environment variable pada Preview/Production bila auth diinginkan. Tambahkan `LOG_LEVEL` bila perlu. Jangan atur `XAI_API_KEY`: server ini menyediakan MCP tools sendiri dan tidak mem-proxy API chat xAI.
4. Deploy. Gunakan URL connector **`https://<deployment-domain>/mcp`** (bukan `/api/mcp`). Uji `https://<deployment-domain>/healthz`.

Vercel mengoperasikan Go runtime dalam status Beta menurut dokumentasi platform. Jalankan tes deployment dan koneksi Grok pada environment yang Anda pilih sebelum mengandalkannya untuk produksi.

## Tambahkan ke Grok

1. Deploy server pada host yang menyediakan URL publik **HTTPS**.
2. Buka [grok.com/connectors](https://grok.com/connectors), lalu pilih **New Connector → Custom**.
3. Masukkan `https://<deployment-domain>/mcp` sebagai URL server. Pilih/masukkan autentikasi Bearer bila `AUTH_TOKEN` diaktifkan.
4. Di percakapan Grok, minta: “Panggil tool `halo` dengan nama `Nino`, lalu panggil `ping`.”
5. Jika tool tidak muncul, cek URL `/mcp`, secret auth, deployment logs, dan status `GET /healthz`.

Jangan berikan URL localhost atau alamat IP private ke Grok; server Grok perlu menjangkau endpoint publik.

## Uji lokal dengan tunnel

Jalankan server pada port 3000, lalu pada terminal lain gunakan salah satu:

```bash
ngrok http 3000
# atau
cloudflared tunnel --url http://localhost:3000
```

Salin URL HTTPS yang diberikan tunnel dan tambahkan `/mcp` di akhirnya pada Grok. URL tunnel gratis dapat berubah; gunakan domain tetap untuk integrasi yang perlu stabil.

## Docker

```bash
docker build -t grok-ok .
docker run --rm -p 8080:8080 \
  -e AUTH_TOKEN="$(openssl rand -hex 32)" \
  -e LOG_LEVEL=info \
  grok-ok
```

Container berjalan sebagai non-root. Uji `http://localhost:8080/healthz`.

## Catatan implementasi

- Implementasi memakai SDK resmi [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk), dipin melalui `go.mod`/`go.sum`.
- Stateless HTTP menghindari ketergantungan pada session affinity dan tidak memakai penyimpanan sesi.
- Bearer auth bersifat satu-token sederhana, bukan OAuth. Jangan gunakan token yang sama untuk banyak tenant tanpa kebijakan rotasi dan akses yang sesuai.
- PRD disimpan sebagai [`PRD.md`](PRD.md). License MIT/Apache dan CI masih keputusan terbuka di PRD; tidak dipilih otomatis.
