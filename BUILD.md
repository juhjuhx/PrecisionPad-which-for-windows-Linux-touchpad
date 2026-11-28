# Build and verification
Go 1.23+ (reference 1.23.2), Python 3.11+, Git. Linux: C compiler and Bash; Node.js optional for JS syntax check. On CachyOS/Arch, manually install missing tools with `sudo pacman -S --needed go gcc python git nodejs`. Windows: use your approved package manager. Build never installs tools.

`python3 -B scripts/build.py` on Linux; `python -B scripts/build.py` on Windows. The fixed recipe runs Go tests and vet, builds both x64 targets, checks executable headers and offline hybrid fixtures. Linux also runs race, demo HTTP, hardened C compilation, uninstall mocks and fake libinput ABI. Windows runs Go tests natively; Linux-specific steps are explicitly skipped. Optional Playwright tests are separate. Native app smoke and physical touchpad behavior are distinct gates.

Outputs: `artifacts/rebuild/` (ignored by Git). Real hardware: start demo, then inspect KDE Wayland/libinput versions or Windows PTP report mode. Keep spare mouse and recovery access, no automatic shim install, no elevated privileges. Test setting readback, effective behavior, drag/cancel/release, rollback, and native gestures. Never claim physical success without actual evidence.
