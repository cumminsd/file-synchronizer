# File Synchronizer Installation Guide

Welcome to File Synchronizer! Because this is a free, open-source application, it does not use expensive commercial code-signing certificates.

Depending on your operating system, you may see a security warning the first time you run the application. This is normal for open-source software. Below is a guide on how to safely bypass these warnings.

---

## Windows

When you run the portable `.exe` or the Setup Installer for the first time, Windows Defender SmartScreen will likely block it.

1. A blue window will appear stating: **"Windows protected your PC"**.
2. Click the **"More info"** link right beneath the text.
3. A **"Run anyway"** button will appear at the bottom. Click it to launch the application.
4. Windows will remember this choice, and you will not be prompted again.

---

## macOS

macOS includes a security feature called Gatekeeper that blocks apps from "Unidentified Developers".

### Option 1 (Easiest):

1. Locate the `File Synchronizer` app (either in your Downloads folder or your Applications folder).
2. **Right-click** (or Control-click) on the app icon.
3. Select **Open** from the context menu.
4. A warning dialog will appear saying it is from an unidentified developer. Click the **Open** button in this dialog.
5. You only need to do this once. Future launches can be done normally by double-clicking.

### Option 2 (System Settings):

1. Double-click the app. A dialog will tell you it cannot be opened because it is from an unidentified developer. Click **OK**.
2. Open your Mac's **System Settings**.
3. Navigate to **Privacy & Security**.
4. Scroll down to the "Security" section. You will see a message saying "File Synchronizer was blocked from use because it is not from an identified developer."
5. Click **Open Anyway** (you may need to enter your Mac password).

---

## Linux

Linux distributions generally do not require code signing for standalone binaries, but because the application uses your native desktop environment for its user interface, you must have the required WebKit and GTK libraries installed.

### Dependencies

On Debian/Ubuntu-based systems, install the required libraries:
`sudo apt install libwebkit2gtk-4.1-0 libgtk-3-0`
*(Note: depending on how the binary was built or your OS version, you may need `libwebkit2gtk-4.0-37` instead).*

On Fedora/RHEL-based systems:
`sudo dnf install webkit2gtk3 gtk3`

### Installation

1. Extract the `.tar.gz` archive.
2. The provided `.desktop` file can be placed in `~/.local/share/applications/` to add the app to your system launcher.
3. If executing the binary directly, ensure it has execute permissions:
   `chmod +x synchronizer-linux-amd64`

---

## Verifying Integrity

To ensure the files you downloaded have not been tampered with, a `SHA256SUMS.txt` file is provided with every release on the GitHub Releases page. You can verify the checksum of your downloaded file matches the official checksum published by the project.
