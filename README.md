# PrecisionPad

Lightweight touchpad preferences for Windows Precision Touchpad and KDE Plasma on Wayland, inspired by macOS interaction patterns.

**0.1.0-preview-r04 / ENGINEERING_PREVIEW.** Real Windows PTP and KDE hardware behavior remains unverified. Experimental three-finger drag is opt-in; hybrid/unknown HID descriptors are rejected. Linux native support is preferred over the optional experimental shim.

[繁體中文](README.zh-TW.md) · [Build](BUILD.md) · [Architecture](docs/ARCHITECTURE.md) · [Release gate](RELEASE-GATE.md)

Go 1.23+ and Python 3.11+ are required. Linux also needs a C compiler and Bash for the full recipe. Run `python3 -B scripts/build.py` (Windows: `python -B scripts/build.py`). Start the matching binary under `artifacts/rebuild/` with `--demo` first. Demo does not change real device settings. Use the application's Quit action.

## License
Public-source preview. Project-wide license not yet selected. Existing third-party MIT notices are preserved in `native/`. See THIRD_PARTY_NOTICES.md. Public visibility alone is not an open-source license for original project code.
