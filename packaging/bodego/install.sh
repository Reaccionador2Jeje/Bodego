#!/bin/sh
set -eu
cd "$(dirname "$0")"
test "$(id -u)" = 0 || { echo "Run with sudo"; exit 1; }
command -v systemctl >/dev/null
test -x ./bodegod
test -x ./bodego
install -d /etc/bodego /usr/local/bin
install -m 755 bodegod bodego /usr/local/bin/
if [ ! -e /etc/bodego/daemon.json ]; then
 install -m 644 bodegod.json /etc/bodego/daemon.json
fi
install -m 644 bodegod.service /etc/systemd/system/bodegod.service
systemctl daemon-reload
systemctl enable --now bodegod
systemctl status bodegod --no-pager
