[← Stratum FW on Debian 13](../../README.md)

<div align="center">

# Stratum Cloud Agent (`plusclouds-agent`)

**Autonomous PlusClouds / Leo Orchestration Agent for Stratum Firewall Cloud Edition (`FreeBSD 15.1-RELEASE`)**

<p align="center">
  <a href="https://stratumfw.com/plusclouds/"><img src="https://img.shields.io/badge/Powered_by-PlusClouds-0ea5e9?style=for-the-badge" alt="Powered by PlusClouds"></a>
  <a href="https://stratumfw.com/"><img src="https://img.shields.io/badge/Stratum_FW-Cloud_Edition_v0.43.1-6366f1?style=for-the-badge" alt="Stratum FW Cloud Edition v0.43.1"></a>
  <a href="https://stratumfw.com/manual/installation/#stratum-fw-cloud-edition"><img src="https://img.shields.io/badge/Operations-22_stratum.*_JSON_Calls-10b981?style=for-the-badge" alt="22 stratum.* JSON Operations"></a>
  <a href="https://github.com/kaanozkan-81/stratum-panel"><img src="https://img.shields.io/badge/Platform-FreeBSD_15.1_%2B_pf-f59e0b?style=for-the-badge" alt="FreeBSD 15.1 + pf"></a>
</p>

<br>

<img src="../images/stratum_cloud_agent_architecture.svg" alt="PlusClouds Agent & Stratum FW Cloud Edition Architecture" width="100%">

</div>

## Stratum FW Cloud Edition Integration (`v0.41.1 – v0.43.1`)

Built from this repository as the **`plusclouds-agent`** FreeBSD package inside **Stratum FW Cloud Edition** (`stratum-fw-cloud-<version>-amd64.iso`), this agent bridges [**PlusClouds**](https://stratumfw.com/plusclouds/) (`cloud.plusclouds.com` / Leo orchestration) directly with the Stratum Firewall control plane without requiring interactive web-panel sign-in:

* **Cloud Edition Release Parity (`v0.43.1` — December 12, 2026):** Both the Standard Edition channel and the dedicated signed Cloud Edition channel carry **`v0.43.1`**. In `v0.43.1`, first-boot cloud provisioning waits strictly for platform settings to apply rather than holding or stopping newly started services — keeping DHCP, DNS, NTP, and log collectors running immediately on first boot.
* **Boot-Time Config-Drive Provisioning (`cidata` / `pc-meta-data.json`):** Matches virtual NICs by MAC address (`WAN` via DHCP on the public network; `LAN` / `OPT` with platform IP, prefix, MTU, and automatic DHCP server on private networks) and synchronizes the host name and `admin` password. Only platform-changed attributes are updated; customer firewall rules, NAT, VPNs, and DHCP customizations are never overwritten.
* **22 Structured `stratum.*` JSON Operations:** JSON in and JSON out across appliance state, config-drive sync, firewall rules, port forwards, DHCP ranges and static mappings, OpenVPN users (with certificates and `.ovpn` profiles), WAN web-panel access, and password management. Invalid requests alter nothing, and passwords or private keys are **never** written to logs.
* **Self-Healing Daemon & Template Sealing:** Starts automatically at boot, restarts itself after **30 seconds** if interrupted, rotates logs daily, and pairs with `stratum-cloud seal --yes --poweroff` to strip per-machine secrets before saving golden cloud templates.
* **Documentation & Ecosystem:** [Installation & Cloud Edition Manual](https://stratumfw.com/manual/installation/#stratum-fw-cloud-edition) · [Türkçe Kurulum Kılavuzu](https://stratumfw.com/tr/manual/installation/#stratum-fw-cloud-edition-bulut-sürümü) · [PlusClouds Infrastructure](https://stratumfw.com/plusclouds/) · [Stratum FW Main Repo (`stratum-panel`)](https://github.com/kaanozkan-81/stratum-panel)

## More

- [The Stratum FW module on FreeBSD](stratum-fw.md): operations, packaging, boot order, build
- [pfSense firewall and NAT API](pfsense-firewall-api.md)
- [Notes on the pfSense code](for-claude.md)

## pfSense/FreeBSD: automated install

`install.sh` installs the binary and an rc.d service (pfSense uses FreeBSD's rc.d, not systemd) in one step, and starts it. Safe to re-run for upgrades.

```bash
make build-freebsd            # or build-freebsd-arm64 for Netgate 1100/2100/4100
scp -r bin rc.d install.sh root@<pfsense-ip>:/root/plusclouds-agent-install/
ssh root@<pfsense-ip> 'cd /root/plusclouds-agent-install && ./install.sh'
```

This installs the binary to `/usr/local/bin/plusclouds-agent`, the rc.d script to `/usr/local/etc/rc.d/plusclouds-agent`, enables it in `/etc/rc.conf.local` (**not** `/etc/rc.conf` — pfSense regenerates that file from `config.xml` on every config save, which would silently drop a manually-added enable flag), and starts it. Manage it afterward with the standard `service plusclouds-agent {start,stop,status}`.

No local checkout? `scripts/pfsense-install.sh` does the same thing by downloading a GitHub release directly — paste this into a pfSense shell:

```sh
fetch -qo - https://raw.githubusercontent.com/plusclouds/pfsense.agent/master/scripts/pfsense-install.sh | sh
```

**Boot start note:** pfSense replaces the entire boot sequence with its own `/etc/pfSense-rc`, which only calls a hardcoded handful of specific scripts by name and never does a generic scan of `/usr/local/etc/rc.d/` (unlike stock FreeBSD's rcorder/`local_startup` mechanism) — so the `rc.conf.local` enable flag alone does **not** make this start automatically at boot, only `service plusclouds-agent start`/`stop`/`status` recognize it. Both installers additionally register the start command in pfSense's built-in `system/afterbootupshellcmd` config.xml field (run once at the end of every boot, no extra package required), which is what actually gets it running after a reboot.

There's no config file to set up — like the Linux/Windows agent, it reads its identity and runtime settings from the config-drive ISO the platform attaches to the VM (see [Attach the config-drive](../../README.md#3-attach-the-config-drive)). If this VM has no config-drive (e.g. local testing), set `PLUSCLOUDS_AGENT_*` env vars in `/etc/plusclouds/environment` and run `service plusclouds-agent restart`.

## Boot-time provisioning from ISO metadata (pfSense)

On pfSense/FreeBSD, the agent applies two pieces of config from the ISO config-drive metadata (`pc-meta-data.json`) automatically on boot — **not** via a NATS command, since NATS itself is only reachable once the network config is correct.

| Step | Marker | Behavior |
|---|---|---|
| Network config | `/var/db/plusclouds-agent/netconfig.applied` | Runs at most once, tracked by its marker file, and retries on the next boot until it succeeds. Matches each metadata NIC to a local interface by MAC address and sets static IP/subnet/gateway/DNS/MTU on interfaces that are **already assigned** in the base image (wan/lan/optN role assignment is out of scope). Snapshots the live config first; after applying, attempts a real, non-retrying NATS connect as a verification probe. If the platform can't be reached, it **reverts** to the snapshot and leaves the marker unset so it retries next boot — only a verified-successful apply is marked done. |
| Password | *(none)* | Runs on **every** agent start — no marker. Sets the ISO metadata's password on pfSense's default superuser account (matched by uid 0, not by name — see `SetDefaultUserPassword`). Deliberately not gated by a marker: a marker here would trust the script's self-reported success, and a silently-broken script reporting a false positive would permanently suppress every future attempt, even surviving an agent upgrade that fixes the bug (this happened in practice). Re-applying the same password is idempotent, so it just always runs. |

The two steps are independent — a reverted network change does not block password provisioning, and vice versa. A NIC whose `network.gateway` is `null` in the metadata gets its static IP/subnet set with no gateway/default route configured — the agent never guesses a route.
