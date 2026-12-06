# Grok Connector untuk Vercel

API proxy serverless berbasis Go yang menerima format Chat Completions dan meneruskannya ke API xAI/Grok. API key xAI tetap berada di server; klien hanya menggunakan token connector.

## Endpoint

- `GET /api/health` — memeriksa bahwa fungsi berjalan.
- `POST /api/chat` — meneruskan permintaan ke `https://api.x.ai/v1/chat/completions`.

Permintaan `/api/chat` wajib memiliki header `Authorization: Bearer <CONNECTOR_API_KEY>` dan JSON dengan `model` serta `messages`. Field Chat Completions lain seperti `temperature`, `max_tokens`, atau `stream` diteruskan ke xAI.

Contoh:

```bash
curl -X POST "$BASE_URL/api/chat" \
  -H "Authorization: Bearer $CONNECTOR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"grok-4.1-fast","messages":[{"role":"user","content":"Hai!"}]}'
```

Gunakan model yang tersedia pada akun xAI Anda; nama model di contoh hanya ilustrasi. Request dan respons mengikuti API kompatibel OpenAI xAI. Streaming (`"stream": true`) juga diteruskan.

## Jalankan lokal

```bash
export XAI_API_KEY="..."
export CONNECTOR_API_KEY="..."
go run ./cmd/local
```

Runner lokal mendengarkan pada port 3000 secara default (atau gunakan `PORT` untuk menggantinya). Jangan commit rahasia. `go test ./...` dan `go build ./...` dapat dijalankan untuk pemeriksaan lokal. Vercel menganggap setiap file Go pada direktori `/api` sebagai Go Function; `go.mod` berada di root proyek.

## Deploy ke Vercel

1. Push folder proyek ini ke repository Git lalu impor repository tersebut di Vercel, atau jalankan `vercel` dari folder proyek.
2. Di **Project Settings → Environment Variables**, tambahkan `XAI_API_KEY` dan `CONNECTOR_API_KEY` untuk environment yang digunakan (Preview/Production sesuai kebutuhan).
3. Deploy dan uji `GET /api/health`.
4. Panggil `POST /api/chat` dengan token connector. Jangan pernah mengirim `XAI_API_KEY` ke browser atau aplikasi klien.

Buat token connector acak yang panjang, misalnya dengan `openssl rand -hex 32`. Token ini berfungsi sebagai autentikasi sederhana, bukan pengganti rate limiting atau autentikasi pengguna. Untuk penggunaan publik/produksi, tambahkan pembatasan laju dan kontrol akses sesuai kebutuhan.

## Batasan

Connector membatasi body permintaan sampai 2 MiB dan waktu tunggu upstream sekitar 110 detik. Tidak ada penyimpanan percakapan; setiap request bersifat stateless. Endpoint health tidak memeriksa validitas API key xAI atau kredensial connector.
