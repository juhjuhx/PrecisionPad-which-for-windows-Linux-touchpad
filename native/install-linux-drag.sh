#!/usr/bin/env bash
set -euo pipefail
umask 077
unit=plasma-kwin_wayland.service
config="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/$unit.d"
libdir="$HOME/.local/lib/precisionpad"
lib="$libdir/libprecisionpad-drag.so"
drop="$config/95-precisionpad-drag.conf"
marker="$lib.sha256"
content=$(printf '[Service]\nEnvironment="LD_PRELOAD=%s"' "$lib")
fail(){ printf '%s\n' "$*" >&2; exit 1; }
[[ $(id -u) != 0 ]] || fail 'Do not run this script as root.'
case "${1:---check}" in
 --uninstall)
  if [[ ! -e "$drop" && ! -L "$drop" && ! -e "$lib" && ! -L "$lib" && ! -e "$marker" && ! -L "$marker" ]]; then
   echo 'No PrecisionPad installation found; no changes made.'; exit 0
  fi
  # Only uninstall a complete, unchanged installation owned by this installer.
  for f in "$drop" "$lib" "$marker"; do
   [[ -f "$f" && ! -L "$f" ]] || fail 'Incomplete or legacy install; inspect files manually. Nothing removed.'
  done
  [[ $(cat -- "$drop") == "$content" ]] || fail 'Drop-in changed externally; review manually.'
  saved=$(cat -- "$marker")
  [[ "$saved" =~ ^[0-9a-f]{64}$ ]] || fail 'Invalid ownership marker; nothing removed.'
  actual=$(sha256sum -- "$lib"); actual=${actual%% *}
  [[ "$saved" == "$actual" ]] || fail 'Helper changed externally; nothing removed.'
  rm -- "$drop"
  if ! systemctl --user daemon-reload; then
   if ! (set -o noclobber; printf '%s\n' "$content" > "$drop"); then
    fail 'Reload failed and drop-in restore failed; review manually. Helper preserved.'
   fi
   fail 'Reload failed; restored drop-in, helper preserved.'
  fi
  rm -- "$lib" "$marker"
  echo 'Removed PrecisionPad user drop-in; log out and back in to unload the module.'; exit 0;;
 --check|--install) ;;
 *) fail 'Usage: install-linux-drag.sh --check | --install | --uninstall';;
esac
[[ "${XDG_SESSION_TYPE:-}" == wayland ]] || fail 'KDE Wayland session required.'
[[ "$lib" =~ ^/[a-zA-Z0-9_./-]+$ ]] || fail 'Unsupported path; no changes made.'
[[ "$(systemctl --user show "$unit" -p LoadState --value)" == loaded ]] || fail 'KWin user service not loaded.'
kwin=$(command -v kwin_wayland) || fail 'kwin_wayland not found.'
kwin=$(readlink -f "$kwin")
execinfo=$(systemctl --user show "$unit" -p ExecStart --value)
[[ "$execinfo" == *"path=$kwin ;"* ]] || fail 'Unexpected KWin executable; no changes made.'
command -v getcap >/dev/null || fail 'getcap is required for capability check.'
[[ ! -u "$kwin" && ! -g "$kwin" ]] || fail 'Secure-execution KWin; refusing preload.'
caps=$(getcap "$kwin") || fail 'Cannot inspect KWin capabilities.'
[[ -z "$caps" ]] || fail 'KWin has file capabilities. Use a native KWin patch/setting instead; no changes made.'
# Do not override any other preload configuration.
if [[ -e "$drop" || -L "$drop" ]]; then fail 'Existing PrecisionPad drop-in; uninstall before reinstallation.'; fi
if systemctl --user show "$unit" -p Environment --value | grep -q 'LD_PRELOAD='; then fail 'Existing service preload; no changes made.'; fi
if systemctl --user show-environment | grep -q '^LD_PRELOAD='; then fail 'Existing session preload; no changes made.'; fi
if [[ -s /etc/ld.so.preload ]]; then fail 'Existing global preload; review manually.'; fi
runtime=$(ldconfig -p | awk '/libinput\.so\.10 .*x86-64/{if(!found){print $NF;found=1}}')
[[ -n "$runtime" && -r "$runtime" ]] || fail 'Cannot find libinput x86-64 runtime.'
nm -D "$runtime" | grep 'libinput_device_config_3fg_drag_set_enabled' >/dev/null || fail 'libinput 1.28+ three-finger API required.'
source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
[[ -f "$source_dir/libprecisionpad-drag.so" ]] || fail 'Compiled helper not found.'
if [[ "${1:---check}" == --check ]]; then echo 'Preflight passed; no changes made.'; exit 0; fi
mkdir -p -- "$config" "$libdir"
[[ ! -e "$lib" && ! -L "$lib" && ! -e "$marker" && ! -L "$marker" ]] || fail 'Existing helper or marker; inspect manually.'
command -v sha256sum >/dev/null || fail 'sha256sum is required.'
# Reserve the helper and marker without overwriting existing files.
if ! (set -o noclobber; cat -- "$source_dir/libprecisionpad-drag.so" > "$lib"); then fail 'Cannot create helper; inspect any partial file.'; fi
if ! chmod 0644 -- "$lib"; then rm -f -- "$lib"; fail 'Cannot set helper permissions.'; fi
hash=$(sha256sum -- "$lib"); hash=${hash%% *}
if ! (set -o noclobber; printf '%s\n' "$hash" > "$marker"); then rm -f -- "$lib"; fail 'Cannot create ownership marker.'; fi
if ! (set -o noclobber; printf '%s\n' "$content" > "$drop"); then rm -f -- "$marker" "$lib"; fail 'Cannot create drop-in.'; fi
if ! systemctl --user daemon-reload; then rm -f -- "$drop" "$marker" "$lib"; fail 'Reload failed; removed new files.'; fi
echo 'Installed only for the KWin user service. Log out and back in. No KWin restart was performed.'
