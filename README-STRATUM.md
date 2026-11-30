# stratum.agent

The PlusClouds agent (`plusclouds/pfsense.agent`, MIT) with the **Stratum FW Cloud Edition** module.

This repository is `plusclouds/pfsense.agent` with the Stratum commits on top, so it can be forked or merged
back without conflicts. Nothing in the agent's existing behaviour changes on pfSense, Linux or Windows.

## What it adds

- `internal/modules/stratum/` - every `stratum.*` operation is handed to the firewall's own tool,
  `/usr/local/stratum/bin/stratum-cloud op <operation>`, with the parameters as JSON on stdin and one JSON reply.
  The firewall validates, stores and applies the change exactly like its web panel does.
- `internal/dispatcher` - `stratum.*` routing; `"stratum.*"` accepted in `allowed_operations`; refused requests
  (`invalid`, `not_found`, `unknown_op`) map to `rejected`, apply failures to `failed`; secrets in parameters and
  results never logged; `vm.reboot` / `vm.shutdown` use `shutdown(8)` on FreeBSD.
- `internal/publisher` - the operations' schemas in the capabilities event (only on a Stratum FW).
- `cmd/agent/main.go` - on a Stratum FW the pfSense boot provisioning is skipped: the firewall provisions itself
  from the same config drive at every start (network ports, host name, password).

## Operations (version 1)

| Area | Operations |
| --- | --- |
| State | `stratum.state`, `stratum.sync`, `stratum.apply` |
| Firewall rules | `stratum.rule.list`, `stratum.rule.create`, `stratum.rule.delete` |
| Port forwards | `stratum.forward.list`, `stratum.forward.create`, `stratum.forward.delete` |
| OpenVPN | `stratum.vpn.enable`, `stratum.vpn.users`, `stratum.vpn.user.create`, `stratum.vpn.user.profile`, `stratum.vpn.user.delete` |
| DHCP | `stratum.dhcp.list`, `stratum.dhcp.set`, `stratum.dhcp.static.create`, `stratum.dhcp.static.delete`, `stratum.dhcp.leases` |
| Access | `stratum.panel_access`, `stratum.set_password`, `stratum.initial_password` |

Parameters and examples: `internal/modules/stratum/catalog.go` and the integration document.

## Build (FreeBSD amd64)

```sh
CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o plusclouds-agent ./cmd/agent
go test ./internal/modules/stratum/ ./internal/dispatcher/ ./internal/publisher/
```
