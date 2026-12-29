#!/bin/sh
# The files of a release, in dist/release (run by .github/workflows/release.yml).
set -e
cd "$(dirname "$0")/.."
V=$(cat cloud/VERSION); O=dist/release; rm -rf $O; mkdir -p $O
X=github.com/plusclouds/ubuntu-agent/internal/config.AgentVersion
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X $X=$V" -o $O/stratum-agent-linux-amd64 ./cmd/agent
cp cloud/install.sh cloud/stratum-cloud-install.sh $O/
sed -n "/^payload()/,/^STRATUM_PAYLOAD\$/p" cloud/stratum-cloud-install.sh | sed '1d;$d' | base64 -d > $O/stratum-fw_${V}_all.deb
S=$(sed -n 's/^STRATUM_SHA="\(.*\)"$/\1/p' cloud/stratum-cloud-install.sh); echo "$S  $O/stratum-fw_${V}_all.deb" | sha256sum -c --quiet
(cd $O && sha256sum * > SHA256SUMS)
ls -l $O
