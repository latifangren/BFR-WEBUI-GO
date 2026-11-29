# BFR-WEBUI-GO Installation Guide (English)

This document provides a step-by-step guide to installing and running **BFR-WEBUI-GO** on root-accessed Android devices (using Magisk, KernelSU, or APatch).

---

## 📋 System Requirements

1. Rooted Android device (Android 8.0+ recommended, ARM64 / `aarch64` architecture).
2. One of the following Root Managers:
   - **Magisk** v20.4+
   - **KernelSU** v0.6.0+
   - **APatch** v10.7+
3. At least ~25MB of free storage space.

---

## 🚀 Installation Methods

### Method 1: Installing via Modul Zip (Recommended)

1. Download the latest module zip release package `bfr-webui-go-vX.Y.Z.zip` from the [GitHub Releases page](https://github.com/latifangren/BFR-WEBUI-GO/releases).
   - For public distribution without proprietary baseband code, use the `-nomodem.zip` artifact.
   - For full hardware features (Qualcomm QRTR/DIAG, Samsung SecRIL, Tensor Shannon), use the standard full zip.
2. Open your Root Manager application (**Magisk App**, **KernelSU App**, or **APatch App**).
3. Go to the **Modules** section.
4. Select **Install from storage** and choose the downloaded zip file.
5. Wait for the flashing process to complete, then **Reboot** your device.

---

### Method 2: Manual Installation via Root Terminal / Shell

If you wish to test or install the binary manually without wrapping it into a zip package:

1. Copy the `webui` binary to the modules directory:
   ```bash
   su
   mkdir -p /data/adb/modules/bfr_webui_go
   cp /sdcard/Download/webui /data/adb/modules/bfr_webui_go/
   chmod 755 /data/adb/modules/bfr_webui_go/webui
   chown root:root /data/adb/modules/bfr_webui_go/webui
   ```

2. Create a basic `module.prop` metadata file:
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

3. Create the boot service script `service.sh`:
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

4. Launch the boot script manually or reboot:
   ```bash
   /data/adb/modules/bfr_webui_go/service.sh &
   ```

---

## 🌐 Accessing the WebUI

1. Ensure your Android device and PC/laptop are connected to the same local Wi-Fi or hotspot network.
2. Open a modern web browser (Google Chrome, Kiwi Browser, Microsoft Edge, Firefox).
3. Access the WebUI address:
   - **HTTP Port 80**:
     ```text
     http://localhost:80
     ```
     *Or from another device in the same local network:*
     ```text
     http://<YOUR_ANDROID_IP>:80
     ```
   - **HTTPS Port 443 (Recommended for WebCodecs & Scrcpy)**:
     ```text
     https://<YOUR_ANDROID_IP>:443
     ```
     > **Scrcpy WebCodecs Note**: The *Remote Screen (Scrcpy)* feature utilizes modern browser `WebCodecs` APIs for hardware H.264 video decoding. Modern browsers strictly require a **Secure Context** (HTTPS or `localhost`). If accessing over a remote LAN IP, either connect via HTTPS (`:443`) or forward ports via ADB (`adb forward tcp:8080 tcp:80` and open `http://localhost:8080`).

4. Enter the default password on login:
   ```text
   bfr
   ```

---

## ⚙️ Configuration Customization (Optional)

You can override default passwords, ports, or performance settings by setting **Environment Variables** before launching the service.

Example adding a custom configuration inside `/data/adb/modules/bfr_webui_go/service.sh`:

```bash
export PORT=80
export BFR_PASSWORD="YourSuperSecurePassword123"
export BFR_SU_BIN="su"      # default: auto-detect (su, ksu, apatch)
export BFR_SCRCPY_FPS=60    # target FPS for scrcpy video streaming
export BFR_SCRCPY_BITRATE=8000000 # 8 Mbps bitrate
$MODDIR/webui > /dev/null 2>&1 &
```

---

## ❓ Troubleshooting & FAQ

- **WebUI cannot be opened/timed out:**
  Verify if the process is running using a root terminal:
  ```bash
  su -c "pgrep -f webui"
  ```
  Check the execution log:
  ```bash
  cat /data/adb/modules/bfr_webui_go/webui.log
  ```
- **Forgot Password:**
  Modify the `BFR_PASSWORD` value in your startup script or delete cached session data in `/data/adb/modules/bfr_webui_go/`, then restart the service.
- **Scrcpy Black Screen or Low Framerate (~3 FPS):**
  Ensure `scrcpy-server.jar` is present in the module `bin/` directory and port `7007` is accessible. Connect via HTTPS or `localhost` to ensure the browser enables hardware `WebCodecs` decoding.
