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

## Running on Stratum FW

The Stratum FW Cloud Edition image ships this agent as the package `plusclouds-agent` (same version as the
firewall, updated from the Cloud Edition's own signed channel). The files in `packaging/freebsd/`:

| File | Installed as | What it does |
| --- | --- | --- |
| `rc.d/plusclouds_agent` | `/usr/local/etc/rc.d/plusclouds_agent` | Starts the agent at boot after the firewall has applied the config drive (`REQUIRE: stratum_cloud`); `daemon(8)` restarts it 30 seconds after it stops (for example while the NATS server is out of reach) |
| `newsyslog.conf.d/plusclouds-agent.conf` | `/usr/local/etc/newsyslog.conf.d/` | Rotates the agent's log daily or at 1 MB, 7 kept, compressed; the agent is told to reopen it (SIGHUP to `daemon(8)`) |

Boot order on a Cloud Edition machine:

1. `stratum_cloud` reads the config drive and applies host name, network ports and password (a few seconds), before
   the console starts - the setup wizard never runs.
2. `plusclouds_agent` starts and connects out to NATS; no port is opened on the firewall.
3. `stratum.*` commands are handed to `/usr/local/stratum/bin/stratum-cloud op` (parameters on stdin).

Template images: `stratum-cloud seal --yes --poweroff` stops the agent and removes its copy of the config drive
(`/var/lib/plusclouds`, which holds the API key and password), its state and logs, with every other per-machine
secret, so each machine created from the template starts clean.

## Build (FreeBSD amd64)

```sh
CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o plusclouds-agent ./cmd/agent
go test ./internal/modules/stratum/ ./internal/dispatcher/ ./internal/publisher/
```
