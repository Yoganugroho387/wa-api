# Panduan Upload ke GitHub (Repo Publik `wa-api`)

Kamu sudah punya repo publik: `https://github.com/<USERNAME>/wa-api`
Ganti `<USERNAME>` dengan username GitHub kamu.

## 1. Inisialisasi Git (sekali saja)

Jalankan di folder `wa-api`:

```bash
cd wa-api
git init
git branch -M main
git remote add origin https://github.com/<USERNAME>/wa-api.git
```

Kalau repo GitHub sudah ada isinya (README dari inisialisasi), tarik dulu:

```bash
git pull origin main --allow-unrelated-histories
```

## 2. Cek file yang akan masuk

Pastikan `data/` dan `.db` TIDAK ikut:

```bash
git status
```

## 3. Commit & Push

```bash
git add .
git commit -m "feat: WA API with whatsmeow (QR/pairing login, send text/image, groups, docs)"
git push -u origin main
```

Kalau diminta login, gunakan Personal Access Token GitHub (atau `gh auth login` jika ada GitHub CLI).

## 4. Supaya GitHub Contributions "Hijau" (tetap jujur & bermanfaat)

Setiap commit yang berisi perubahan nyata ke proyek akan menambah kotak hijau di profil.
Ide commit kecil yang berguna (bukan spam):

1. `docs: tambah contoh curl di README`
2. `feat: endpoint status dan health`
3. `test: unit test event buffer`
4. `feat: kirim gambar dari URL`
5. `refactor: pisahkan handler per domain (sesi, pesan, grup)`
6. `docs: dokumentasi halaman /docs`
7. `feat: dukung API_TOKEN untuk autentikasi`
8. `chore: tambah .env.example dan .gitignore`

Kalau kamu mau, saya bisa bantu pecah fitur berikutnya (misal webhook, kirim dokumen, poll)
supaya ada commit bermanfaat tiap hari.

## Catatan Keamanan

- **Jangan commit** `data/`, file `*.db`, atau kunci sesi WhatsApp. `.gitignore` sudah mengamankan ini.
- Jika `data/` tidak sengaja ter-commit, segera `git rm -r --cached data` dan rotate session (logout lalu login ulang).
- Jangan taruh `API_TOKEN` asli di repo; cukup di `.env` lokal.
