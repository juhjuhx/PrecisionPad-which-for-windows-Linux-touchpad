# Architecture
```mermaid
flowchart TD
 UI[HTML CSS JS] --> API[Loopback HTTP JSON]
 API --> CORE[Go core: profiles, validation, rollback]
 CORE --> W[Windows PTP registry / Raw Input / HID / SendInput]
 CORE --> L[Linux KWin D-Bus]
 L -. optional .-> C[libinput C shim]
```
Frontend resources are embedded in the binary. The local server checks Host, Origin and a per-process token. Saved preferences, draft values, observed settings and actual effective behavior are distinct. Platform adapters perform capability checks and attempt rollback. Windows experimental drag is limited to qualifying complete parallel reports. The Python hybrid oracle is outside the native input path. Prefer Linux native support; the shim is optional and not automatically installed.
