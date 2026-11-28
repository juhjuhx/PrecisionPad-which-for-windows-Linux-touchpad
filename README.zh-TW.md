# PrecisionPad 0.1.0-preview-r04

跨平台觸控板設定工具。目標為 macOS 式操作；目前是工程預覽版，不是完成實機驗收的正式版。

## R04 變更（工程預覽）
- Windows AAP 0=最高敏感度，2=中等；不修改全機 registry，也不宣稱登錄值讀回等同實機生效。
- 三指拖曳增加保守 descriptor preflight；不支援或未知 hybrid 報告模式拒絕啟動，現有逐 frame 檢查保留。
- 停止時 SendInput 釋放失敗會回報錯誤、保留合成按鍵所有權供重試；外部強制終止或 UIPI 仍可能造成按鍵未釋放。不得視為實機安全認證。
- 「預覽系統差異」為唯讀操作，區分偏好、草稿、觀測值、尚未驗證的實際行為。DEMO 不允許實際系統預覽。
- `tools/hybrid_frame.py` 僅是已正規化、完整 frame 的離線 fixture oracle，未接入 Raw Input、未處理 raw HID bytes、Scan Time rollover、跨 frame 重組或裝置拔插。

## 啟動

- Linux x86-64（KDE Plasma Wayland）：下載解壓縮，執行 `chmod +x PrecisionPad-linux-x86_64`，再執行 `./PrecisionPad-linux-x86_64`。
- Windows x64（Windows 11 / Precision Touchpad）：雙擊 `PrecisionPad-windows-x64.exe`。未簽章的預覽執行檔，請先核對 SHA256，不要關閉系統安全防護。可先在非重要工作環境中測試。
- 主程式會啟動僅限 127.0.0.1 的本機設定介面，並嘗試以預設瀏覽器開啟。沒有網路服務、帳號、遠端遙測或管理員權限需求。若瀏覽器未開啟，將終端機印出的本機網址貼至瀏覽器。
- `--demo` 使用模擬裝置，可先操作介面、儲存偏好，不修改真實裝置。
- `--no-open` 不自動開瀏覽器。`--version` 顯示版本與目標平台。
- 請使用介面的「停止並離開」；關閉瀏覽器頁面不會停止背景主程式。

## 功能與限制

| 項目 | Linux KDE Wayland | Windows PTP |
|---|---|---|
| 指標速度、自然滾動、輕觸、雙擊拖曳 | KWin D-Bus，逐項能力檢查與讀回 | 使用者登錄設定，讀回驗證；可能須重新登入 |
| 滾動倍率、自適應/Flat | 視 KWin 及裝置支援 | 未實作對應調整 |
| 雙指右鍵與滾動 | 優先選用支援的原生模式；停用需使用原生設定 | PTP 原生設定 |
| 捏合縮放 | 由應用程式、原生堆疊處理 | PTP 原生設定 |
| 三指拖曳 | 原生支援優先；另附可選 libinput 模組，見 Linux-native-drag.md | 實驗性 Raw Input / SendInput，引擎預設停用，單一 PTP 裝置及完整平行 HID 回報限定 |
| 四指桌面手勢 | 保留原生 KWin 動畫 | 使用系統進階手勢設定 |
| 慣性、Force Touch、觸覺回饋 | 保留原生實作；未模擬或自行控制硬體 | 同左 |

偏好包含指標速度、原生手勢選項與 Windows 實驗引擎拖曳倍率、移動門檻、抬手續拖時間。主程式不自動安裝驅動、不修改 kernel、不讀取其他 HID 類別、不建立開機常駐。請先在安全的測試視窗測試，尤其是實驗性拖曳。若 Windows 拖曳引擎遇到不相容回報，會取消拖曳或不進入拖曳狀態；強制終止、UIPI 限制或系統錯誤仍可能影響釋放滑鼠按鈕。四指手勢及逾時釋放為設計中的保護措施，不是實機已驗證的保證。

## Windows 手勢

先以系統觸控板設定關閉三指滑動、三指輕觸以及雙擊拖曳，再啟用實驗性三指拖曳。若登錄檢查不通過，引擎拒絕啟動。建議四指左右切換桌面，四指向上工作檢視，四指向下顯示桌面。系統原生手勢由設定介面管理，本版不直接覆寫四指映射。

## 設定與回復

程式會先記錄預計變更的原值，寫入後逐項讀回；中途失敗嘗試復原。尚有待確認的備份時，不允許再次套用，請復原或確認保留。若裝置身分改變或設定被其他程式修改，不會強制覆寫，保留備份供人工處理。

- Linux: `${XDG_CONFIG_HOME:-$HOME/.config}/PrecisionPad/`
- Windows: `%APPDATA%\PrecisionPad\`
- `profile.json` 是偏好；`rollback.json` 是尚未確認的備份。確認保留會清除該次備份。

## 建置

Go 1.23+，主程式無第三方 Go 依賴。Linux 選配模組需要 C 編譯器。

```sh
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o PrecisionPad-linux-x86_64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o PrecisionPad-windows-x64.exe .
cc -O2 -Wall -Wextra -Werror -fPIC -fvisibility=hidden -shared -Wl,-z,relro,-z,now -o native/libprecisionpad-drag.so native/libinput-drag.c -ldl -pthread
```

`tests/http_smoke.py` 測試 Linux 執行檔本機 HTTP 和偏好儲存。`tests/ui_smoke.py` 是 Playwright 的瀏覽器測試；本次執行環境的 Chromium 管理政策拒絕本機頁面，尚未完成 UI E2E。`tests/fake-*.c` 為 libinput 模擬 ABI 測試。請參閱 RELEASE-GATE.md 與 BUILD.md。
