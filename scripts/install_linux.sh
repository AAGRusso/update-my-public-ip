#!/bin/bash

set -e

APP_NAME="update-my-public-ip"
CONFIG_FILE="/etc/${APP_NAME}.conf"
SERVICE_FILE="/etc/systemd/system/${APP_NAME}.service"
TIMER_FILE="/etc/systemd/system/${APP_NAME}.timer"

echo "--- ${APP_NAME} Linux Installer ---"

# Check root
if [ "$EUID" -ne 0 ]; then
    echo "Error: Run as root (sudo)"
    exit 1
fi

# Find executable
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN_PATH="$(dirname "$SCRIPT_DIR")/bin/${APP_NAME}"

if [ ! -f "$BIN_PATH" ]; then
    echo "Error: Binary not found at ${BIN_PATH}"
    echo "Run build.sh first"
    exit 1
fi

# Install binary
install -m 755 "$BIN_PATH" "/usr/local/bin/${APP_NAME}"
echo "Binary installed to /usr/local/bin/${APP_NAME}"

# Install config if not exists
if [ ! -f "$CONFIG_FILE" ]; then
    SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
    CONF_SRC="$(dirname "$SCRIPT_DIR")/configs/${APP_NAME}.conf"
    EXAMPLE_SRC="$(dirname "$SCRIPT_DIR")/configs/${APP_NAME}.conf.example"
    if [ -f "$CONF_SRC" ]; then
        install -m 600 "$CONF_SRC" "$CONFIG_FILE"
        echo "Config installed to ${CONFIG_FILE}"
    elif [ -f "$EXAMPLE_SRC" ]; then
        install -m 600 "$EXAMPLE_SRC" "$CONFIG_FILE"
        echo "Config (example) installed to ${CONFIG_FILE}"
        echo "IMPORTANT: Edit ${CONFIG_FILE} with your Cloudflare credentials"
    fi
else
    echo "Config ${CONFIG_FILE} already exists, skipping"
fi

# Read interval from config
INTERVAL=$(grep "^Interval=" "$CONFIG_FILE" 2>/dev/null | cut -d= -f2)
INTERVAL=${INTERVAL:-5}

# Create service
cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=Cloudflare DDNS Updater
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/${APP_NAME}
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# Create timer
cat > "$TIMER_FILE" <<EOF
[Unit]
Description=Run Cloudflare DDNS Updater every ${INTERVAL} minutes

[Timer]
OnBootSec=1min
OnUnitActiveSec=${INTERVAL}min
Persistent=true

[Install]
WantedBy=timers.target
EOF

# Enable and start
systemctl daemon-reload
systemctl enable --now "${APP_NAME}.timer"

echo ""
echo "Installed successfully!"
echo "Timer interval: ${INTERVAL} minutes"
echo ""
echo "Commands:"
echo "  sudo systemctl status ${APP_NAME}.timer   # Check timer status"
echo "  sudo systemctl start ${APP_NAME}.service   # Run now"
echo "  sudo journalctl -u ${APP_NAME}             # View logs"
echo "  sudo nano ${CONFIG_FILE}                   # Edit config"
