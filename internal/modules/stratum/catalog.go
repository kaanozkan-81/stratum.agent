package stratum

import "github.com/plusclouds/ubuntu-agent/internal/protocol"

func s(name, desc string, req bool) protocol.OperationParam {
	return protocol.OperationParam{Name: name, Type: "string", Required: req, Description: desc}
}

func b(name, desc string) protocol.OperationParam {
	return protocol.OperationParam{Name: name, Type: "boolean", Description: desc}
}

var apply = b("apply", "Apply at once (default true). false: store only; stratum.apply applies everything stored.")

const addrHelp = "any, self (the firewall), internet, an interface's network (lan, opt1 ...), an IPv4 address or network, or an alias name; a leading ! means not."

// Catalog describes the stratum.* operations for the capabilities event.
var Catalog = map[string]protocol.OperationSchema{
	"stratum.state": {Operation: "stratum.state",
		Description: "The firewall's settings as JSON: interfaces with live addresses, rules, port forwards, OpenVPN users and connections, panel access. No secrets."},
	"stratum.sync": {Operation: "stratum.sync",
		Description: "Read the config drive again (as at a start) and apply what changed (network ports, host name, password).",
		Params:      []protocol.OperationParam{apply}},
	"stratum.apply": {Operation: "stratum.apply", Description: "Apply every stored change."},
	"stratum.rule.list": {Operation: "stratum.rule.list", Description: "Firewall rules, in order, with their ids.",
		Params: []protocol.OperationParam{s("interface", "Only this interface (wan, lan, opt1 ...).", false)}},
	"stratum.rule.create": {Operation: "stratum.rule.create", Description: "Add a firewall rule (traffic coming in on an interface). Returns the rule with its id.",
		Params: []protocol.OperationParam{
			s("interface", "wan, lan, opt1 ...", true), s("action", "pass (default), block or reject.", false),
			s("protocol", "any (default), tcp, udp, tcp/udp or icmp.", false), s("source", addrHelp, false),
			s("destination", addrHelp, false), s("destination_port", "Port, range (8000:8100) or port alias; tcp/udp only.", false),
			s("description", "Free text.", false), s("position", "top, or bottom (default).", false),
			b("log", "Log matching packets."), apply}},
	"stratum.rule.delete": {Operation: "stratum.rule.delete", Description: "Remove a firewall rule by id.",
		Params: []protocol.OperationParam{s("id", "The rule's id.", true), apply}},
	"stratum.forward.list": {Operation: "stratum.forward.list", Description: "Port forwards (inbound NAT) with their ids."},
	"stratum.forward.create": {Operation: "stratum.forward.create", Description: "Forward a port on an interface's address to an internal host (the matching firewall rule is implied).",
		Params: []protocol.OperationParam{
			s("interface", "wan (default), or another interface.", false), s("protocol", "tcp (default), udp or tcp/udp.", false),
			s("destination_port", "Port or range on the firewall.", true), s("target_ip", "Internal host.", true),
			s("target_port", "Port on the host (default: the same).", false), s("source", addrHelp, false),
			s("description", "Free text.", false), apply}},
	"stratum.forward.delete": {Operation: "stratum.forward.delete", Description: "Remove a port forward by id.",
		Params: []protocol.OperationParam{s("id", "The port forward's id.", true), apply}},
	"stratum.vpn.enable": {Operation: "stratum.vpn.enable", Description: "Turn the OpenVPN server on or off, or change its port / protocol / reachable networks.",
		Params: []protocol.OperationParam{b("enabled", "Default true."), {Name: "port", Type: "integer", Description: "Default 1194."},
			s("protocol", "udp (default) or tcp.", false),
			{Name: "access_networks", Type: "array", Description: "Interfaces whose networks VPN clients reach (default: all internal)."},
			b("allow_internet", "Send the clients' internet traffic through the firewall."),
			s("public_host", "Address or host name the clients connect to (comma separated, tried in order); empty: the platform's public address, else the WAN address.", false), apply}},
	"stratum.vpn.users": {Operation: "stratum.vpn.users", Description: "OpenVPN server state and users (certificate, connected)."},
	"stratum.vpn.user.create": {Operation: "stratum.vpn.user.create",
		Description: "A VPN-only user with a certificate; the first one turns the server on. Returns the password and the .ovpn profile (secrets: shown once).",
		Params: []protocol.OperationParam{s("name", "2-32 characters: a-z 0-9 . _ - (starts with a letter).", true),
			{Name: "password", Type: "string", Sensitive: true, Description: "At least 10 characters; generated when empty."},
			s("description", "Free text.", false), apply}},
	"stratum.vpn.user.profile": {Operation: "stratum.vpn.user.profile", Description: "The .ovpn profile of an existing VPN user again (contains the private key).",
		Params: []protocol.OperationParam{s("name", "User name.", true)}},
	"stratum.vpn.user.delete": {Operation: "stratum.vpn.user.delete", Description: "Take VPN access away and revoke the certificate (existing profiles stop working).",
		Params: []protocol.OperationParam{s("name", "User name.", true), apply}},
	"stratum.dhcp.list": {Operation: "stratum.dhcp.list", Description: "DHCP server of the internal networks: on/off, range, lease, DNS, fixed addresses (with ids).",
		Params: []protocol.OperationParam{s("interface", "Only this interface (lan, opt1 ...).", false)}},
	"stratum.dhcp.set": {Operation: "stratum.dhcp.set", Description: "Turn an internal network's DHCP server on or off, or change its range, lease, DNS servers, gateway. Only the given fields change.",
		Params: []protocol.OperationParam{s("interface", "lan, opt1 ...", true), b("enabled", "Hand out addresses."),
			s("range_start", "First address handed out.", false), s("range_end", "Last address handed out.", false),
			s("lease", "1h, 4h, 12h, 1d or 7d.", false), {Name: "dns", Type: "array", Description: "Up to 3 DNS servers (empty: the firewall)."},
			s("gateway", "Default gateway given to clients (empty: the firewall).", false), apply}},
	"stratum.dhcp.static.create": {Operation: "stratum.dhcp.static.create", Description: "A fixed address for a device, by its MAC address. Returns it with its id.",
		Params: []protocol.OperationParam{s("interface", "lan, opt1 ...", true), s("mac", "aa:bb:cc:dd:ee:ff", true),
			s("ip", "An address in the interface's network.", true), s("hostname", "Name given to the device.", false),
			s("description", "Free text.", false), apply}},
	"stratum.dhcp.static.delete": {Operation: "stratum.dhcp.static.delete", Description: "Remove a fixed address by id.",
		Params: []protocol.OperationParam{s("id", "The fixed address's id.", true), apply}},
	"stratum.dhcp.leases": {Operation: "stratum.dhcp.leases", Description: "Addresses handed out now (interface, IP, MAC, host name, seconds left, fixed or not).",
		Params: []protocol.OperationParam{s("interface", "Only this interface.", false)}},
	"stratum.panel_access": {Operation: "stratum.panel_access", Description: "Web panel (and optionally SSH) from WAN.",
		Params: []protocol.OperationParam{b("wan", "Reachable from WAN."),
			{Name: "sources", Type: "array", Description: "Only from these addresses / networks (empty: any)."},
			b("ssh", "Include SSH."), apply}},
	"stratum.set_password": {Operation: "stratum.set_password", Description: "Password of the panel administrator 'admin' and root (default), or of another panel user.",
		Params: []protocol.OperationParam{s("username", "Default admin.", false),
			{Name: "password", Type: "string", Required: true, Sensitive: true, Description: "At least 10 characters."}}},
	"stratum.initial_password": {Operation: "stratum.initial_password",
		Description: "The password the firewall made at its first start when the config drive gave none (secret).",
		Params:      []protocol.OperationParam{b("consume", "Remove it from the firewall after reading.")}},
}

// offered is the installed firewall's own list; nil until it was read.
var offered []string

// SetOffered takes the operations the installed firewall version offers. Call
// it once, before the agent starts publishing.
func SetOffered(ops []string) { offered = append([]string{}, ops...) }

// Schemas describes the operations to announce: the firewall's own list when it
// is known (an operation newer than this agent is described by its name only),
// else Catalog.
func Schemas() map[string]protocol.OperationSchema {
	if offered == nil {
		return Catalog
	}
	out := make(map[string]protocol.OperationSchema, len(offered))
	for _, op := range offered {
		if !Handles(op) {
			continue
		}
		if sc, ok := Catalog[op]; ok {
			out[op] = sc
			continue
		}
		out[op] = protocol.OperationSchema{Operation: op,
			Description: "Stratum FW operation; its parameters are checked by the firewall."}
	}
	return out
}
