Install or update on Debian 13, as root:

```sh
wget -qO- https://github.com/kaanozkan-81/stratum.agent/releases/latest/download/install.sh | sh
```

**Firewall 0.56.2**
- The panel's administrator is the user name and password the cloud platform gave the machine; a password changed on the platform is taken over at the next start.
- A machine made from an image that was never configured starts over by itself, with its own keys, certificate and accounts.

**Cloud agent**
- Runs on the Debian Cloud Edition as well: firewall operations (`stratum.*`) over the platform's connection, announced from the installed firewall's own list.
- Leaves the network ports to the firewall.
- Brought up to the platform's current agent (scheduled tasks, LVM disk growth, service auto-heal).
