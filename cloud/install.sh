#!/bin/sh
# Stratum FW Cloud Edition: the firewall and its cloud agent on Debian 13, always the latest release, as root:
#   wget -qO- https://github.com/kaanozkan-81/stratum.agent/releases/latest/download/install.sh | sh
# Everything comes from the GitHub release, checked against its SHA256SUMS; stratumfw.com is not needed.
# Run again it updates both; the firewall's settings stay. Everything is inside functions: a download that breaks off
# half way does nothing.
REPO=kaanozkan-81/stratum.agent
URL=${STRATUM_RELEASE_URL:-https://github.com/$REPO/releases/latest/download}
DIR=/usr/local/stratum-agent
UNIT=plusclouds-agent.service
DROP=/etc/systemd/system/$UNIT.d

fail() { echo "ERROR: $1"; exit 1; }
get() {   # get NAME: into the current directory, three tries
  n=0
  while [ $n -lt 3 ]; do
    if command -v curl >/dev/null; then curl -fsSL --connect-timeout 20 -o "$1" "$URL/$1" && return 0
    else wget -q --timeout=20 --tries=1 -O "$1" "$URL/$1" && return 0; fi
    n=$((n + 1)); sleep 3
  done
  fail "could not download $1 from GitHub. $2"
}

agent() {  # the platform's own agent service, running the Stratum build of the agent
  if ! systemctl cat $UNIT >/dev/null 2>&1; then echo "Cloud agent: this machine has no $UNIT, not needed here."; return 0; fi
  mkdir -p $DIR "$DROP"; [ -f $DIR/agent ] && cp -p $DIR/agent $DIR/agent.old
  install -m 755 stratum-agent-linux-amd64 $DIR/agent.new && mv $DIR/agent.new $DIR/agent
  # a drop-in: the platform writes its own program and service file again at every start, this stays
  printf '# Stratum FW: the platform agent with the firewall operations (stratum.*). Delete this file to go back.\n[Service]\nExecStart=\nExecStart=%s/agent\n' $DIR > "$DROP/50-stratum.conf"
  systemctl daemon-reload; systemctl restart $UNIT
  sleep 8
  r=$(systemctl show -p NRestarts --value $UNIT)
  if systemctl is-active -q $UNIT && [ "${r:-0}" = 0 ]; then rm -f $DIR/agent.old; echo "Cloud agent: $($DIR/agent --version 2>/dev/null) is running"; return 0; fi
  if [ -f $DIR/agent.old ]; then mv $DIR/agent.old $DIR/agent; else rm -f "$DROP/50-stratum.conf"; rmdir "$DROP" 2>/dev/null; fi
  systemctl daemon-reload; systemctl reset-failed $UNIT; systemctl restart $UNIT
  echo "WARNING: the Stratum agent did not stay up, the previous agent is back (journalctl -u $UNIT). The firewall is not affected."
}

main() {
  [ "$(id -u)" = 0 ] || fail "run this as root (su -). Nothing was changed."
  [ "$(uname -m)" = x86_64 ] || fail "x86_64 only. Nothing was changed."
  umask 022; T=$(mktemp -d /var/tmp/stratum-release.XXXXXX) || exit 1; trap 'rm -rf "$T"' EXIT; cd "$T" || exit 1
  echo "Downloading the latest Stratum release from GitHub..."
  for f in SHA256SUMS stratum-cloud-install.sh stratum-agent-linux-amd64; do get $f "Nothing was changed."; done
  for f in stratum-cloud-install.sh stratum-agent-linux-amd64; do
    grep " $f\$" SHA256SUMS | sha256sum -c --quiet >/dev/null 2>&1 || fail "$f is damaged. Nothing was changed."
  done
  sh ./stratum-cloud-install.sh "$@" < /dev/null || exit 1
  echo; agent
}

main "$@"
