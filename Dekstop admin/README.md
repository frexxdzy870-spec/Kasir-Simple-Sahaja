# Sahaja Admin (Desktop)

Launcher Windows untuk halaman admin POS Kedai Kopi Sahaja
(https://kasir-simple-sahaja.vercel.app/admin).

- Membuka admin di jendela aplikasi sendiri (tanpa address bar/tab) memakai Microsoft Edge bawaan Windows 10/11 (cadangan: Google Chrome).
- Login, ukuran, dan posisi jendela tersimpan di `%LOCALAPPDATA%\SahajaAdmin`, terpisah dari browser biasa.
- Monitoring tetap update walau jendela di-minimize (throttling background dimatikan).
- Selalu memuat versi web terbaru, jadi tiap update di Vercel otomatis ikut.
- Ganti alamat tanpa build ulang: buat file `url.txt` di samping exe berisi URL baru.

## Build ulang
Butuh Go 1.21+.

    python3 tools/mkicon_syso.py app.ico rsrc_windows_amd64.syso   # hanya jika ganti ikon
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o SahajaAdmin.exe .

Di Windows (PowerShell): `$env:GOOS="windows"; go build -ldflags "-H windowsgui -s -w" -o SahajaAdmin.exe .`
