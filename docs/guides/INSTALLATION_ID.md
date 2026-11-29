# Panduan Instalasi BFR-WEBUI-GO (Bahasa Indonesia)

Dokumen ini berisi panduan langkah demi langkah untuk menginstal dan menjalankan **BFR-WEBUI-GO** di perangkat Android yang telah di-root (menggunakan Magisk, KernelSU, atau APatch).

---

## 📋 Persyaratan Sistem

1. Perangkat Android ter-root (Android 8.0+ direkomendasikan, arsitektur ARM64 / `aarch64`).
2. Salah satu Root Manager berikut:
   - **Magisk** v20.4+
   - **KernelSU** v0.6.0+
   - **APatch** v10.7+
3. Ruang penyimpanan minimal ~25MB bebas.

---

## 🚀 Cara Instalasi

### Metode 1: Instalasi via Zip Modul (Direkomendasikan)

1. Unduh rilis file zip modul terbaru `bfr-webui-go-vX.Y.Z.zip` dari [Halaman Releases GitHub](https://github.com/latifangren/BFR-WEBUI-GO/releases).
   - Untuk rilis publik tanpa dependensi vendor modem, gunakan varian `-nomodem.zip`.
   - Untuk rilis penuh (dengan modul Qualcomm/Samsung/Shannon), gunakan paket rilis penuh.
2. Buka aplikasi Root Manager Anda (**Magisk App**, **KernelSU App**, atau **APatch App**).
3. Masuk ke menu **Modules** / **Modul**.
4. Pilih **Install from storage** / **Pasang dari penyimpanan** dan pilih file zip yang telah diunduh.
5. Tunggu proses flashing selesai, lalu lakukan **Reboot / Muat Ulang Perangkat**.

---

### Metode 2: Instalasi Manual via Terminal / Shell Root

Jika Anda ingin memasang atau menguji binary secara manual tanpa membuat paket modul zip:

1. Salin biner `webui` ke direktori modul:
   ```bash
   su
   mkdir -p /data/adb/modules/bfr_webui_go
   cp /sdcard/Download/webui /data/adb/modules/bfr_webui_go/
   chmod 755 /data/adb/modules/bfr_webui_go/webui
   chown root:root /data/adb/modules/bfr_webui_go/webui
   ```

2. Buat file `module.prop` dasar:
   ```bash
   cat << 'EOF' > /data/adb/modules/bfr_webui_go/module.prop
   id=bfr_webui_go
   name=BFR WEBUI GO
   version=v1.2.9
   versionCode=129
   author=latifangren
   description=High-performance Android System WebUI & Control Panel built in Go & Svelte 5.
   EOF
   ```

3. Buat script startup `service.sh`:
   ```bash
   cat << 'EOF' > /data/adb/modules/bfr_webui_go/service.sh
   #!/system/bin/sh
   MODDIR=${0%/*}
   BOOT_WAIT=0
   until [ "$(getprop sys.boot_completed)" = "1" ]; do
       BOOT_WAIT=$((BOOT_WAIT + 1))
       if [ "$BOOT_WAIT" -ge 150 ]; then
           break
       fi
       sleep 2
   done
   chmod 755 "$MODDIR/webui"
   "$MODDIR/webui" --apply-tweaks
   if ! pgrep -f "$MODDIR/webui" >/dev/null 2>&1; then
       nohup "$MODDIR/webui" > "$MODDIR/webui.log" 2>&1 &
   fi
   EOF
   chmod 755 /data/adb/modules/bfr_webui_go/service.sh
   ```

4. Jalankan service secara langsung atau reboot perangkat:
   ```bash
   /data/adb/modules/bfr_webui_go/service.sh &
   ```

---

## 🌐 Cara Mengakses WebUI

1. Pastikan perangkat Android dan komputer/laptop Anda terhubung ke jaringan Wi-Fi lokal atau hotspot yang sama.
2. Buka browser modern (Google Chrome, Kiwi Browser, Microsoft Edge, Firefox).
3. Akses alamat WebUI:
   - **HTTP Port 80**:
     ```text
     http://localhost:80
     ```
     *Atau dari perangkat lain di jaringan yang sama:*
     ```text
     http://<IP_ANDROID_ANDA>:80
     ```
   - **HTTPS Port 443 (Sangat Direkomendasikan untuk Scrcpy)**:
     ```text
     https://<IP_ANDROID_ANDA>:443
     ```
     > **Catatan Scrcpy WebCodecs**: Fitur *Remote Screen Mirroring (Scrcpy)* memerlukan konteks peramban yang aman (*Secure Context*) untuk mendekode streaming video H.264 melalui API `WebCodecs`. Jika mengakses via IP eksternal tanpa domain, akses melalui port HTTPS (`:443`) atau lakukan port-forwarding via ADB (`adb forward tcp:8080 tcp:80` sehingga diakses via `http://localhost:8080`).

4. Masukkan password default saat login:
   ```text
   bfr
   ```

---

## ⚙️ Kustomisasi Konfigurasi (Optional)

Anda dapat merubah password, port, atau opsi lainnya dengan menyetel **Environment Variables** sebelum layanan berjalan. 

Contoh menambahkan konfigurasi kustom di `/data/adb/modules/bfr_webui_go/service.sh`:

```bash
export PORT=80
export BFR_PASSWORD="PasswordSangatAman123"
export BFR_SU_BIN="su"      # default: auto-detect (su, ksu, apatch)
export BFR_SCRCPY_FPS=60    # target FPS scrcpy streaming (default: 60)
export BFR_SCRCPY_BITRATE=8000000 # 8 Mbps
$MODDIR/webui > /dev/null 2>&1 &
```

---

## ❓ Troubleshooting & Pertanyaan Umum

- **WebUI tidak bisa dibuka:**
  Periksa apakah daemon `webui` berjalan dengan terminal root:
  ```bash
  su -c "pgrep -f webui"
  ```
  Lihat file log jika terjadi error saat startup:
  ```bash
  cat /data/adb/modules/bfr_webui_go/webui.log
  ```
- **Lupa Password:**
  Ubah variabel `BFR_PASSWORD` di `service.sh` atau hapus file sesi tersimpan di `/data/adb/modules/bfr_webui_go/`, lalu restart service.
- **Scrcpy Layar Hitam atau FPS Rendah (~3 FPS):**
  Periksa apakah `scrcpy-server.jar` terpasang di `bin/` modul dan pastikan port `7007` tidak terblokir oleh firewall lokal. Gunakan port HTTPS atau akses via `localhost` agar browser mengizinkan API WebCodecs.
