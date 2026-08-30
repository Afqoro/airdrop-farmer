# airdrop-farmer 🪂

Bot monitor airdrop sederhana untuk VPS: polling feed berita airdrop, filter keyword, dedupe, dan kirim notifikasi ke Telegram. Single binary Go, tanpa dependency eksternal.

Ini **versi aman untuk pemula**: tidak menyentuh wallet/private key sama sekali — murni monitoring + notifikasi. Task on-chain (check-in, faucet, swap) bisa ditambahkan nanti sebagai modul terpisah.

## Fitur

| Fitur | Keterangan |
|---|---|
| Multi-feed paralel | RSS 2.0 & Atom, digabung & diurutkan terbaru |
| Keyword filter | `-keywords "airdrop,testnet"` |
| Dedupe state | JSON di `~/.airdrop-farmer/state.json`, nggak lapor dobel |
| Notifikasi Telegram | via Bot API; tanpa token → mode print-only |
| Mode daemon | loop dengan jitter ±6% biar pola poll nggak metronomik |
| Anti-spam | maks 10 item per notifikasi |

## Build

```bash
go build -o airdrop-farmer .
```

## Pakai

```bash
# Run sekali (cocok untuk cron)
./airdrop-farmer -mode once

# Daemon dengan notifikasi Telegram
export TG_BOT_TOKEN="123456:ABC..."
export TG_CHAT_ID="987654321"
./airdrop-farmer -mode daemon -interval 30m

# Feed & keyword custom
./airdrop-farmer -feeds "https://airdrops.io/feed/,https://cointelegraph.com/rss" -keywords "airdrop,testnet,faucet"
```

## Flags

| Flag | Default | Keterangan |
|---|---|---|
| `-mode` | `once` | `once` atau `daemon` |
| `-interval` | `30m` | interval poll (daemon) |
| `-feeds` | decrypt.co + cointelegraph | daftar URL feed, dipisah koma |

> Catatan: `airdrops.io/feed` memblokir IP VPS (HTTP 403, proteksi Cloudflare). Jangan dipakai sebagai default; `decrypt.co/feed` adalah penggantinya.
| `-keywords` | `airdrop` | filter judul; kosongkan untuk semua |
| `-tg-token` | env `TG_BOT_TOKEN` | token bot dari @BotFather |
| `-tg-chat` | env `TG_CHAT_ID` | chat ID tujuan |
| `-state` | `~/.airdrop-farmer/state.json` | file state dedupe |

## Setup Telegram (sekali saja)

1. Chat **@BotFather** di Telegram → `/newbot` → dapat token.
2. Chat **@userinfobot** → dapat chat ID kamu.
3. Kirim pesan apa pun ke bot kamu sekali (bot tidak bisa memulai chat).
4. Export token & chat ID sebagai env var.

## Jalanin di VPS sebagai service

```bash
# opsi A: cron (tiap 30 menit)
*/30 * * * * /home/user/apps/airdrop-farmer/airdrop-farmer -mode once >> /tmp/airdrop-farmer.log 2>&1

# opsi B: pm2
pm2 start ./airdrop-farmer --name airdrop-farmer -- -mode daemon -interval 30m
```

## Ekstensi ke arah farming on-chain (hati-hati)

Struktur `internal/` dirancang untuk ditambah modul task:

- `internal/feed/` — pola untuk semua sumber data (tambah scraper Galxe/Layer3 di sini)
- `internal/notify/` — notifikasi (bisa ditambah Discord/dsb)
- Task on-chain: buat `internal/tasks/` dengan interface `Task { Run(ctx) error }`, jadwalkan seperti feed. **Selalu pakai wallet terpisah khusus farming, isi cukup untuk gas saja.**

## Pitfalls

- **Sybil detection**: kalau nanti menambah task multi-wallet, pola identik antar wallet = blacklist. Randomize timing (lihat `jitter()` di main.go).
- **Script pihak ketiga**: jangan pernah pakai bot airdrop yang minta seed phrase.
- Feed bisa berubah format → cek log `feed warn:`; error satu feed tidak menghentikan feed lain.
- Run pertama akan menandai semua item saat ini sebagai "seen" (baseline) — notifikasi berikutnya hanya item baru.
