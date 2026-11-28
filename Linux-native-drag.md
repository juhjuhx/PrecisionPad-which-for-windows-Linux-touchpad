# Linux 選配三指拖曳模組（實驗性）

先確認 KDE 是否已提供原生三指拖曳開關。若已提供，使用原生選項即可，不需要此模組。

`native/libprecisionpad-drag.so` 依 enable-3fg-drag 的 MIT 原始碼設計改寫，透過 libinput 1.28+ 原生 API 啟用三指拖曳，沒有重寫指標或觸控板驅動。只在裝置加入事件時檢查三指能力。它是 LD_PRELOAD 選配模組，不是主程式的必要依賴。此類方式會影響合成器，尚未進行實體裝置／KWin 執行驗證。

先保留可登入的其他工作階段或 TTY，備妥外接滑鼠，關閉重要工作；切勿在 root 下執行，勿全系統 preload，勿移除 KWin file capabilities。

進入解壓縮的資料夾：

```sh
bash native/install-linux-drag.sh --check
```

只有 preflight 通過且理解風險，再手動執行：

```sh
bash native/install-linux-drag.sh --install
```

不會自動重啟合成器。請登出並重新登入。若 KWin 具有 file capabilities、已有其他 preload、libinput API 不相容、服務路徑無法辨識，腳本拒絕安裝；不建議繞過限制。

復原：

```sh
bash native/install-linux-drag.sh --uninstall
```

再登出登入。如果無法正常進入桌面，可從 TTY 用相同使用者執行復原指令。

檔案安裝位置僅為目前使用者的 `~/.local/lib/precisionpad/libprecisionpad-drag.so` 及 `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/plasma-kwin_wayland.service.d/95-precisionpad-drag.conf`。卸載只處理這些特定檔案，不移除其他服務設定。

R03：新增 `libprecisionpad-drag.so.sha256` 所有權雜湊記錄。卸載僅接受完整且未修改的三個檔案；舊版無 marker、缺檔、符號連結、雜湊不符一律拒絕，自行核對來源後人工復原，不可盲目補造 marker。daemon-reload 失敗會嘗試復原 drop-in、保留 helper。實機安裝未測。
