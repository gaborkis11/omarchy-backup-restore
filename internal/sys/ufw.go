package sys

import (
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// UFWRule is one user-added firewall rule, parsed from the "### tuple ###"
// lines ufw keeps in /etc/ufw/user.rules and user6.rules. Restoring it means
// running `ufw <Args()...>`, which ufw skips when the rule already exists.
type UFWRule struct {
	Action    string `json:"action"`              // allow | deny | reject | limit
	Log       string `json:"log,omitempty"`       // "" | log | log-all
	Direction string `json:"direction"`           // in | out
	Iface     string `json:"iface,omitempty"`     // interface name ("on IFACE")
	Proto     string `json:"proto,omitempty"`     // tcp | udp | … ("" = any)
	From      string `json:"from"`                // address or "any"
	FromPort  string `json:"from_port,omitempty"` // port list/range ("" = any)
	FromApp   string `json:"from_app,omitempty"`  // ufw application profile
	To        string `json:"to"`                  // address or "any"
	ToPort    string `json:"to_port,omitempty"`
	ToApp     string `json:"to_app,omitempty"`
	Comment   string `json:"comment,omitempty"`
}

var (
	ufwAddrRe  = regexp.MustCompile(`^[0-9A-Fa-f:./]+$`)
	ufwPortRe  = regexp.MustCompile(`^[0-9]+([:,][0-9]+)*$`)
	ufwIfaceRe = regexp.MustCompile(`^[A-Za-z0-9_.:+-]{1,15}$`)
	ufwProtoRe = regexp.MustCompile(`^[a-z0-9]+$`)
	ufwAppRe   = regexp.MustCompile(`^[A-Za-z0-9 ._+()-]{1,64}$`)
	ufwCommRe  = regexp.MustCompile(`^[^\x00-\x1f\x7f]{0,128}$`)
)

func anyAddr(a string) string {
	if a == "0.0.0.0/0" || a == "::/0" {
		return "any"
	}
	return a
}

// ParseUFWTuple parses the text after "### tuple ###". Route rules and
// anything that does not look like a plain ufw rule return an error.
//
// Format (ufw source): action proto dport dst sport src [dapp sapp] direction [comment=HEX]
func ParseUFWTuple(line string) (UFWRule, error) {
	f := strings.Fields(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "### tuple ###")))
	var r UFWRule
	if len(f) > 0 && strings.HasPrefix(f[len(f)-1], "comment=") {
		if b, err := hex.DecodeString(strings.TrimPrefix(f[len(f)-1], "comment=")); err == nil && ufwCommRe.MatchString(string(b)) {
			r.Comment = string(b)
		}
		f = f[:len(f)-1]
	}
	if len(f) != 7 && len(f) != 9 {
		return r, fmt.Errorf("ufw: unexpected rule: %q", line)
	}
	action := f[0]
	if strings.HasPrefix(action, "route:") {
		return r, fmt.Errorf("ufw: route rules are not restored: %q", line)
	}
	if a, l, ok := strings.Cut(action, "_"); ok {
		action = a
		r.Log = l
		if l != "log" && l != "log-all" {
			return r, fmt.Errorf("ufw: unknown log type: %q", line)
		}
	}
	switch action {
	case "allow", "deny", "reject", "limit":
		r.Action = action
	default:
		return r, fmt.Errorf("ufw: unknown action: %q", line)
	}
	if f[1] != "any" {
		if !ufwProtoRe.MatchString(f[1]) {
			return r, fmt.Errorf("ufw: bad protocol: %q", line)
		}
		r.Proto = f[1]
	}
	port := func(p string) (string, error) {
		if p == "any" {
			return "", nil
		}
		if !ufwPortRe.MatchString(p) {
			return "", fmt.Errorf("ufw: bad port: %q", line)
		}
		return p, nil
	}
	addr := func(a string) (string, error) {
		if !ufwAddrRe.MatchString(a) {
			return "", fmt.Errorf("ufw: bad address: %q", line)
		}
		return anyAddr(a), nil
	}
	var err error
	if r.ToPort, err = port(f[2]); err != nil {
		return r, err
	}
	if r.To, err = addr(f[3]); err != nil {
		return r, err
	}
	if r.FromPort, err = port(f[4]); err != nil {
		return r, err
	}
	if r.From, err = addr(f[5]); err != nil {
		return r, err
	}
	dir := f[6]
	if len(f) == 9 {
		app := func(a string) (string, error) {
			if a == "-" {
				return "", nil
			}
			a = strings.ReplaceAll(a, "%20", " ")
			if !ufwAppRe.MatchString(a) {
				return "", fmt.Errorf("ufw: bad application: %q", line)
			}
			return a, nil
		}
		if r.ToApp, err = app(f[6]); err != nil {
			return r, err
		}
		if r.FromApp, err = app(f[7]); err != nil {
			return r, err
		}
		dir = f[8]
		// with an application profile the port comes from the profile
		if r.ToApp != "" {
			r.ToPort = ""
		}
		if r.FromApp != "" {
			r.FromPort = ""
		}
	}
	d, iface, _ := strings.Cut(dir, "_")
	if d != "in" && d != "out" {
		return r, fmt.Errorf("ufw: bad direction: %q", line)
	}
	r.Direction = d
	if iface != "" {
		if !ufwIfaceRe.MatchString(iface) {
			return r, fmt.Errorf("ufw: bad interface: %q", line)
		}
		r.Iface = iface
	}
	return r, nil
}

// Args renders the rule as `ufw` arguments.
func (r UFWRule) Args() []string {
	args := []string{r.Action, r.Direction}
	if r.Iface != "" {
		args = append(args, "on", r.Iface)
	}
	if r.Log != "" {
		args = append(args, r.Log)
	}
	if r.Proto != "" {
		args = append(args, "proto", r.Proto)
	}
	args = append(args, "from", r.From)
	if r.FromApp != "" {
		args = append(args, "app", r.FromApp)
	} else if r.FromPort != "" {
		args = append(args, "port", r.FromPort)
	}
	args = append(args, "to", r.To)
	if r.ToApp != "" {
		args = append(args, "app", r.ToApp)
	} else if r.ToPort != "" {
		args = append(args, "port", r.ToPort)
	}
	if r.Comment != "" {
		args = append(args, "comment", r.Comment)
	}
	return args
}

// Summary is a short human-readable form ("tcp 22 in on tailscale0 (ssh)").
func (r UFWRule) Summary() string {
	var parts []string
	if r.Proto != "" {
		parts = append(parts, r.Proto)
	}
	switch {
	case r.ToApp != "":
		parts = append(parts, r.ToApp)
	case r.ToPort != "":
		parts = append(parts, r.ToPort)
	}
	if r.Iface != "" {
		parts = append(parts, r.Direction+" "+r.Iface)
	}
	s := r.Action + " " + strings.Join(parts, " ")
	if r.Comment != "" {
		s += " (" + r.Comment + ")"
	}
	return strings.TrimSpace(s)
}

// ParseUFWRules reads the tuples of user.rules and user6.rules. Rules that
// exist for IPv4 and IPv6 with "any" addresses collapse into one. Rules that
// cannot be restored are returned as skipped lines.
func ParseUFWRules(texts ...string) (rules []UFWRule, skipped []string) {
	seen := map[string]bool{}
	for _, t := range texts {
		for _, l := range strings.Split(t, "\n") {
			l = strings.TrimSpace(l)
			if !strings.HasPrefix(l, "### tuple ###") {
				continue
			}
			r, err := ParseUFWTuple(l)
			if err != nil {
				skipped = append(skipped, strings.TrimSpace(strings.TrimPrefix(l, "### tuple ###")))
				continue
			}
			k := strings.Join(r.Args(), "\x00")
			if seen[k] {
				continue
			}
			seen[k] = true
			rules = append(rules, r)
		}
	}
	// order is kept: ufw evaluates rules top to bottom
	return rules, skipped
}
