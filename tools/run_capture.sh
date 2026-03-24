#!/usr/bin/env bash
# Antigravity mitmproxy capture — one-click setup
# Chain: Go LS → Clash TUN → mitmproxy:8080 → Clash:7897 → real proxy → Google
set -euo pipefail

CLASH_PORT="${CLASH_PORT:-7897}"
MITM_PORT="${MITM_PORT:-8080}"
APP_PATH="${APP_PATH:-/Applications/Antigravity.app}"
APP_BIN="$APP_PATH/Contents/MacOS/Electron"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ADDON="$SCRIPT_DIR/capture_antigravity.py"
CA_CERT="$HOME/.mitmproxy/mitmproxy-ca-cert.pem"
AG_SETTINGS="$HOME/Library/Application Support/Antigravity/User/settings.json"
AG_SETTINGS_BAK="$AG_SETTINGS.capture_bak"
CLASH_PROFILES_DIR="$HOME/Library/Application Support/io.github.clash-verge-rev.clash-verge-rev"
CLASH_DIR="$CLASH_PROFILES_DIR/profiles"
AG_PID=""
MITM_PID=""

# Override file IDs (populated by detect_clash_profile)
CLASH_PROXIES_FILE=""
CLASH_RULES_FILE=""
CLASH_MERGE_FILE=""
CLASH_PROXY_GROUP=""

R='\033[0;31m'; G='\033[0;32m'; Y='\033[0;33m'; C='\033[0;36m'; B='\033[1m'; N='\033[0m'
info()  { printf "${C}[*]${N} %s\n" "$*"; }
ok()    { printf "${G}[+]${N} %s\n" "$*"; }
warn()  { printf "${Y}[!]${N} %s\n" "$*"; }
fail()  { printf "${R}[-]${N} %s\n" "$*"; exit 1; }

cleanup() {
    echo ""
    info "Cleaning up..."
    if [ -f "$AG_SETTINGS_BAK" ]; then
        cp "$AG_SETTINGS_BAK" "$AG_SETTINGS"
        rm -f "$AG_SETTINGS_BAK"
        ok "Antigravity settings restored"
    fi
    # Restore Clash override files
    for f in "$CLASH_PROXIES_FILE" "$CLASH_RULES_FILE" "$CLASH_MERGE_FILE"; do
        [ -z "$f" ] && continue
        if [ -f "$CLASH_DIR/${f}.capture_bak" ]; then
            cp "$CLASH_DIR/${f}.capture_bak" "$CLASH_DIR/$f"
            rm -f "$CLASH_DIR/${f}.capture_bak"
        fi
    done
    warn "Clash overrides restored — reload profile in Clash Verge UI!"
    if [ -n "$AG_PID" ] && kill -0 "$AG_PID" 2>/dev/null; then
        kill "$AG_PID" 2>/dev/null
    fi
    pkill -f "Antigravity.app" 2>/dev/null || true
    pkill -f "language_server_macos" 2>/dev/null || true
    if [ -n "$MITM_PID" ] && kill -0 "$MITM_PID" 2>/dev/null; then
        kill "$MITM_PID" 2>/dev/null
        wait "$MITM_PID" 2>/dev/null || true
    fi
    ok "Done. Check captures in: $SCRIPT_DIR/captures/"
}
trap cleanup EXIT

# ── detect active Clash Verge profile ─────────────────────────────
detect_clash_profile() {
    info "Detecting active Clash Verge profile..."
    local profiles_yaml="$CLASH_PROFILES_DIR/profiles.yaml"
    [ -f "$profiles_yaml" ] || fail "profiles.yaml not found at $CLASH_PROFILES_DIR"

    python3 -c "
import yaml, sys, json

data = yaml.safe_load(open('$profiles_yaml'))
current = data.get('current', '')
if not current:
    print('ERROR: no current profile', file=sys.stderr)
    sys.exit(1)

profile = None
for item in data.get('items', []):
    if item.get('uid') == current:
        profile = item
        break

if not profile:
    print(f'ERROR: profile {current} not found', file=sys.stderr)
    sys.exit(1)

opt = profile.get('option', {})
result = {
    'name': profile.get('name', current),
    'file': profile.get('file', ''),
    'proxies': opt.get('proxies', ''),
    'rules': opt.get('rules', ''),
    'merge': opt.get('merge', ''),
}
print(json.dumps(result))
" > /tmp/clash_profile_info.json || fail "Failed to parse profiles.yaml"

    local profile_name profile_file proxies_uid rules_uid merge_uid
    profile_name=$(python3 -c "import json; d=json.load(open('/tmp/clash_profile_info.json')); print(d['name'])")
    profile_file=$(python3 -c "import json; d=json.load(open('/tmp/clash_profile_info.json')); print(d['file'])")
    proxies_uid=$(python3 -c "import json; d=json.load(open('/tmp/clash_profile_info.json')); print(d['proxies'])")
    rules_uid=$(python3 -c "import json; d=json.load(open('/tmp/clash_profile_info.json')); print(d['rules'])")
    merge_uid=$(python3 -c "import json; d=json.load(open('/tmp/clash_profile_info.json')); print(d['merge'])")

    ok "Active profile: $profile_name ($profile_file)"

    [ -n "$proxies_uid" ] || fail "Profile has no proxies override"
    [ -n "$rules_uid" ] || fail "Profile has no rules override"

    CLASH_PROXIES_FILE="${proxies_uid}.yaml"
    CLASH_RULES_FILE="${rules_uid}.yaml"
    CLASH_MERGE_FILE="${merge_uid}.yaml"

    [ -f "$CLASH_DIR/$CLASH_PROXIES_FILE" ] || fail "Proxies file not found: $CLASH_PROXIES_FILE"
    [ -f "$CLASH_DIR/$CLASH_RULES_FILE" ] || fail "Rules file not found: $CLASH_RULES_FILE"

    # Detect the main proxy group name from the profile
    CLASH_PROXY_GROUP=$(python3 -c "
import yaml
data = yaml.safe_load(open('$CLASH_DIR/$profile_file'))
groups = data.get('proxy-groups', [])
for g in groups:
    if g.get('type') == 'select' and 'DIRECT' in g.get('proxies', []):
        name = g['name']
        if '节点选择' in name or '漏网' in name:
            print(name)
            break
else:
    # fallback: first select group
    for g in groups:
        if g.get('type') == 'select':
            print(g['name'])
            break
")
    [ -n "$CLASH_PROXY_GROUP" ] || fail "Cannot detect proxy group name"
    ok "Proxy group for bypass: $CLASH_PROXY_GROUP"
    rm -f /tmp/clash_profile_info.json
}

# ── configure Clash overrides for capture ─────────────────────────
setup_clash_overrides() {
    info "Configuring Clash overrides for mitmproxy capture..."

    # Back up existing overrides
    for f in "$CLASH_PROXIES_FILE" "$CLASH_RULES_FILE"; do
        cp "$CLASH_DIR/$f" "$CLASH_DIR/${f}.capture_bak"
    done
    if [ -n "$CLASH_MERGE_FILE" ] && [ -f "$CLASH_DIR/$CLASH_MERGE_FILE" ]; then
        cp "$CLASH_DIR/$CLASH_MERGE_FILE" "$CLASH_DIR/${CLASH_MERGE_FILE}.capture_bak"
    fi
    ok "Existing overrides backed up"

    # Write proxies override: add mitmproxy-capture
    cat > "$CLASH_DIR/$CLASH_PROXIES_FILE" <<'PROXIES_EOF'
prepend:
  - name: mitmproxy-capture
    type: http
    server: 127.0.0.1
    port: 8080
append: []
delete: []
PROXIES_EOF
    ok "Proxies override: mitmproxy-capture → 127.0.0.1:$MITM_PORT"

    # Write rules override: TUN→mitmproxy, Mixed→real proxy (loop prevention)
    cat > "$CLASH_DIR/$CLASH_RULES_FILE" <<RULES_EOF
prepend:
  - AND,((IN-TYPE,Mixed),(DOMAIN-SUFFIX,googleapis.com)),${CLASH_PROXY_GROUP}
  - AND,((IN-TYPE,Mixed),(DOMAIN-SUFFIX,antigravity-unleash.goog)),${CLASH_PROXY_GROUP}
  - DOMAIN-SUFFIX,googleapis.com,mitmproxy-capture
  - DOMAIN-SUFFIX,antigravity-unleash.goog,mitmproxy-capture
append: []
delete: []
RULES_EOF
    ok "Rules override: googleapis.com + unleash → mitmproxy-capture"
    ok "Loop prevention: Mixed-port → ${CLASH_PROXY_GROUP}"
}

# ── pre-flight ───────────────────────────────────────────────────
info "Pre-flight checks..."
command -v mitmdump >/dev/null 2>&1 || fail "mitmdump not found"
ok "mitmdump $(mitmdump --version 2>/dev/null | head -1 | awk '{print $2}')"
[ -f "$APP_BIN" ] || fail "Antigravity not found at $APP_PATH"
ok "Antigravity: $APP_BIN"
nc -z 127.0.0.1 "$CLASH_PORT" 2>/dev/null || fail "Clash not on :$CLASH_PORT"
ok "Clash proxy: 127.0.0.1:$CLASH_PORT"

if nc -z 127.0.0.1 "$MITM_PORT" 2>/dev/null; then
    warn "Port $MITM_PORT in use, killing..."
    lsof -ti ":$MITM_PORT" 2>/dev/null | xargs kill 2>/dev/null || true
    sleep 1
    nc -z 127.0.0.1 "$MITM_PORT" 2>/dev/null && fail "Port $MITM_PORT still in use."
fi
ok "Port :$MITM_PORT available"

# ── CA cert ──────────────────────────────────────────────────────
if [ ! -f "$CA_CERT" ]; then
    info "Generating mitmproxy CA cert..."
    mitmdump --mode regular@19999 >/dev/null 2>&1 &
    _pid=$!; sleep 2; kill "$_pid" 2>/dev/null; wait "$_pid" 2>/dev/null || true
fi

if ! security find-certificate -c mitmproxy /Library/Keychains/System.keychain >/dev/null 2>&1; then
    echo ""
    warn "mitmproxy CA cert not trusted in system keychain."
    printf "  ${Y}Run this command first, then re-run this script:${N}\n\n"
    printf "  ${B}sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain ~/.mitmproxy/mitmproxy-ca-cert.pem${N}\n\n"
    fail "CA cert required — Go LS rejects mitmproxy certs without it."
fi
ok "CA cert trusted in system keychain"

# ── detect + configure Clash ──────────────────────────────────────
detect_clash_profile
setup_clash_overrides

# ── backup Antigravity settings (for cleanup) ───────────────────
mkdir -p "$(dirname "$AG_SETTINGS")"
[ -f "$AG_SETTINGS" ] && cp "$AG_SETTINGS" "$AG_SETTINGS_BAK" || echo '{}' > "$AG_SETTINGS_BAK"
ok "Antigravity settings backed up"

# ── kill all Antigravity + LS processes ──────────────────────────
warn "Killing any existing Antigravity + language server processes..."
pkill -f "language_server_macos" 2>/dev/null || true
pkill -f "Antigravity.app" 2>/dev/null || true
sleep 1
pkill -9 -f "language_server_macos" 2>/dev/null || true
pkill -9 -f "Antigravity.app" 2>/dev/null || true
sleep 1
if pgrep -f "language_server_macos" >/dev/null 2>&1; then
    fail "Cannot kill language_server — PID: $(pgrep -f language_server_macos)"
fi
ok "All Antigravity processes stopped"

rm -f "$HOME/.gemini/antigravity/daemon/ls_"*.json 2>/dev/null && ok "Removed stale LS discovery files"

# ── START MITMPROXY FIRST (must be ready before Antigravity) ────
info "Starting mitmdump on :$MITM_PORT → Clash:$CLASH_PORT ..."
mitmdump \
    --mode "upstream:http://127.0.0.1:$CLASH_PORT" \
    --listen-port "$MITM_PORT" \
    --ssl-insecure \
    --set block_global=false \
    -s "$ADDON" &
MITM_PID=$!

for i in $(seq 1 15); do
    if nc -z 127.0.0.1 "$MITM_PORT" 2>/dev/null; then break; fi
    sleep 0.5
done
nc -z 127.0.0.1 "$MITM_PORT" 2>/dev/null || fail "mitmdump failed to start"
ok "mitmdump ready (PID $MITM_PID)"

# ── NOW launch Antigravity ───────────────────────────────────────
info "Launching Antigravity..."
NODE_TLS_REJECT_UNAUTHORIZED=0 \
    "$APP_BIN" \
        --ignore-certificate-errors \
    >/dev/null 2>&1 &
AG_PID=$!
sleep 3
ok "Antigravity launched (PID $AG_PID)"

# ── instructions ─────────────────────────────────────────────────
echo ""
printf "${B}${G}════════════════════════════════════════════════════════════════════${N}\n"
printf "${B}  Capture is LIVE (Clash TUN → mitmproxy chain)${N}\n"
printf "${B}${G}════════════════════════════════════════════════════════════════════${N}\n"
echo ""
printf "  ${R}>>> IMPORTANT: Reload Clash Verge profile NOW! <<<${N}\n"
printf "  ${Y}    Clash Verge → Profiles tab → click the refresh/reload button${N}\n"
echo ""
printf "  ${C}Step 1${N}  Wait for startup           → loadCodeAssist / fetchAvailableModels\n"
printf "  ${C}Step 2${N}  Open a code file, wait 5s   → streamGenerateContent (autocomplete)\n"
printf "  ${C}Step 3${N}  Press Tab to accept          → recordCodeAssistMetrics\n"
printf "  ${C}Step 4${N}  Open Chat, send a message    → streamGenerateChat / generateContent\n"
printf "  ${C}Step 5${N}  (optional) more edits        → more samples\n"
echo ""
printf "  ${Y}Press Ctrl+C when done — overrides auto-restore + summary saved.${N}\n"
printf "${G}════════════════════════════════════════════════════════════════════${N}\n"
echo ""

wait "$MITM_PID" 2>/dev/null || true
