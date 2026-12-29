// Package stratum runs Stratum FW Cloud Edition operations (stratum.*).
//
// Stratum FW is a firewall with its own configuration system (Cloud Edition on
// Debian, UTM on FreeBSD); the agent
// does not edit its configuration itself. Every stratum.* operation is handed to
// the firewall's own command line tool:
//
//	/usr/local/stratum/bin/stratum-cloud op <operation>   (parameters as JSON on stdin)
//
// which validates, stores and applies the change exactly like a change made in
// the firewall's web panel, and prints one JSON object:
//
//	{"ok": true,  "op": "...", "v": 1, "result": {...}}
//	{"ok": false, "op": "...", "code": "invalid|not_found|unknown_op|failed", "error": "..."}
//
// Parameters go on stdin, never on the command line, so passwords never show
// in ps(1) or in the executor's audit log (which records the command and its
// arguments only).
//
// On Stratum the firewall also provisions itself from the config drive at
// every start (network ports, host name, password), so the agent's pfSense
// network and pfSense boot provisioning must not run there: see Present.
package stratum

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/plusclouds/ubuntu-agent/internal/executor"
)

// CLI is the firewall's command line tool for the agent.
var CLI = "/usr/local/stratum/bin/stratum-cloud" // a variable for tests only

// Prefix of every operation this module handles.
const Prefix = "stratum."

// timeout for one operation: applying a change reloads the packet filter and
// may restart services (OpenVPN, DNS), well beyond the executor's 30 s default.
const timeout = 5 * time.Minute

// ErrNotStratum is returned when the machine is not a Stratum FW.
var ErrNotStratum = errors.New("stratum operations are only available on Stratum FW (Cloud Edition)")

// OpError is a refused or failed operation, as reported by the firewall.
type OpError struct {
	Op      string
	Code    string // invalid, not_found, unknown_op, failed
	Message string
}

func (e *OpError) Error() string {
	return fmt.Sprintf("%s: %s (%s)", e.Op, e.Message, e.Code)
}

// Rejected reports whether the firewall refused the request without changing
// anything (bad parameters, unknown id or operation) - the dispatcher may map
// it to a "rejected" result instead of "failed".
func (e *OpError) Rejected() bool {
	return e.Code == "invalid" || e.Code == "not_found" || e.Code == "unknown_op"
}

// Present reports whether this machine is a Stratum FW.
func Present() bool {
	st, err := os.Stat(CLI)
	return err == nil && !st.IsDir()
}

// Handles reports whether op belongs to this module.
func Handles(op string) bool { return strings.HasPrefix(op, Prefix) }

// SensitiveParams lists operations whose parameters carry secrets (never logged).
var SensitiveParams = map[string]bool{
	"stratum.set_password":    true,
	"stratum.vpn.user.create": true,
}

// SensitiveResults lists operations whose results carry secrets (a password or
// a VPN profile with its private key): they must reach the platform, but never
// the agent's debug log.
var SensitiveResults = map[string]bool{
	"stratum.vpn.user.create":  true,
	"stratum.vpn.user.profile": true,
	"stratum.initial_password": true,
}

type reply struct {
	OK     bool            `json:"ok"`
	Op     string          `json:"op"`
	Code   string          `json:"code"`
	Error  string          `json:"error"`
	Result json.RawMessage `json:"result"`
}

// Module runs stratum.* operations.
type Module struct {
	exec   *executor.Executor
	logger *zap.Logger
}

// New returns the module (it works only where Present is true).
func New(logger *zap.Logger) *Module {
	return &Module{exec: executor.NewWithTimeout(logger, timeout), logger: logger}
}

// Run executes one operation. params is the command's params object (may be
// empty). The result is the firewall's "result" object, passed on unchanged.
func (m *Module) Run(ctx context.Context, op string, params json.RawMessage) (json.RawMessage, error) {
	if !Handles(op) {
		return nil, fmt.Errorf("not a stratum operation: %q", op)
	}
	if !Present() {
		return nil, ErrNotStratum
	}
	in := []byte(strings.TrimSpace(string(params)))
	if len(in) == 0 || string(in) == "null" {
		in = []byte("{}")
	}
	stdout, stderr, execErr := m.exec.ExecuteWithStdin(ctx, in, CLI, "op", op)
	// stratum-cloud exits 1 when "ok" is false: the JSON on stdout says why.
	var r reply
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		msg := strings.TrimSpace(stderr)
		if len(msg) > 300 {
			msg = msg[len(msg)-300:]
		}
		if execErr != nil {
			return nil, fmt.Errorf("%s: %v %s", op, execErr, msg)
		}
		return nil, fmt.Errorf("%s: unreadable reply from the firewall: %v %s", op, err, msg)
	}
	if !r.OK {
		return nil, &OpError{Op: op, Code: r.Code, Message: r.Error}
	}
	if len(r.Result) == 0 {
		return json.RawMessage("{}"), nil
	}
	return r.Result, nil
}

// Operations returns the operations the installed firewall version offers.
func (m *Module) Operations(ctx context.Context) ([]string, error) {
	if !Present() {
		return nil, ErrNotStratum
	}
	stdout, _, err := m.exec.Execute(ctx, CLI, "ops")
	if err != nil {
		return nil, err
	}
	var r struct {
		OK         bool     `json:"ok"`
		Operations []string `json:"operations"`
	}
	if err := json.Unmarshal([]byte(stdout), &r); err != nil || !r.OK {
		return nil, fmt.Errorf("unreadable operation list from the firewall")
	}
	return r.Operations, nil
}
