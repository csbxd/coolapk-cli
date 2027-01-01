#!/bin/sh
# Capture the request transcript of the ORIGINAL release APK on the phone
# (its diagnostic log records every API request via logResponse), then
# restore the locally built APK. Requires a rooted phone on adb.
#
# Usage: sh scripts/oracle-phone.sh /path/to/mygoolapk-*-android-arm64.apk
set -eu
ORIGINAL_APK=${1:?usage: oracle-phone.sh <original release apk>}
OUT=${ORACLE_OUT:-/tmp/opencode/oracle.jsonl}
PKG=com.lemonfish.mycoolapkgo

adb shell pm clear "$PKG" >/dev/null 2>&1 || true
adb install -r "$ORIGINAL_APK" >/dev/null
adb shell am start -n "$PKG/dev.oneo.nsgo.NsgoActivity" >/dev/null 2>&1 || true
sleep 12
adb shell am force-stop "$PKG" >/dev/null 2>&1 || true
adb pull "/data/data/$PKG/files/logs/diagnostic.log" /tmp/opencode/oracle-diagnostic.log >/dev/null 2>&1 || {
	echo "no diagnostic.log captured" >&2
	exit 1
}
# Extract api: lines: "api: GET /path {k=v ...} HTTP 200 ... in Nms"
# Enable debug logging (api: lines are debug-only) via local-state.json.
python3 - <<'PYEOF'
import json
p='/tmp/opencode/local-state.json'
d=json.load(open(p)); d['debugLogUntil']='2027-01-02T12:00:00Z'
json.dump(d, open(p,'w'), ensure_ascii=False)
PYEOF
adb pull "/data/data/$PKG/files/local-state.json" /tmp/opencode/local-state.json >/dev/null 2>&1 || true
python3 - <<'PYEOF'
import json
p='/tmp/opencode/local-state.json'
d=json.load(open(p)); d['debugLogUntil']='2027-01-02T12:00:00Z'
json.dump(d, open(p,'w'), ensure_ascii=False)
PYEOF
adb push /tmp/opencode/local-state.json "/data/data/$PKG/files/local-state.json" >/dev/null 2>&1 || true
adb shell am force-stop "$PKG" >/dev/null 2>&1 || true
adb shell am start -n "$PKG/dev.oneo.nsgo.NsgoActivity" >/dev/null 2>&1 || true
sleep 12
adb shell am force-stop "$PKG" >/dev/null 2>&1 || true
adb pull "/data/data/$PKG/files/logs/diagnostic.log" /tmp/opencode/oracle-diagnostic.log >/dev/null 2>&1 || true
grep 'api:' /tmp/opencode/oracle-diagnostic.log > "$OUT" || true
echo "oracle transcript: $OUT ($(wc -l < "$OUT") lines)"
# Restore the locally built APK if one is present in dist/releases.
for apk in ../../dist/releases/*-android-arm64.apk; do
	[ -f "$apk" ] && adb install -r "$apk" >/dev/null && echo "restored local build: $apk"
done
