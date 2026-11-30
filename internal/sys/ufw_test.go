package sys

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestParseUFWRules(t *testing.T) {
	c := hex.EncodeToString([]byte("game-stream"))
	v4 := strings.Join([]string{
		"*filter",
		"### tuple ### allow tcp 8080 0.0.0.0/0 any 0.0.0.0/0 in",
		"-A ufw-user-input -p tcp --dport 8080 -j ACCEPT",
		"### tuple ### limit tcp 22 0.0.0.0/0 any 0.0.0.0/0 in comment=" + hex.EncodeToString([]byte("ssh")),
		"### tuple ### allow udp 5000,5001 0.0.0.0/0 any 0.0.0.0/0 in_wg0 comment=" + c,
		"### tuple ### allow udp 53 10.1.0.1 any 10.2.0.0/16 in",
		"### tuple ### deny_log any any 0.0.0.0/0 any 192.0.2.7 in",
		"### tuple ### allow any any 0.0.0.0/0 any 0.0.0.0/0 Demo%20App - in",
		"### tuple ### route:allow any any 0.0.0.0/0 any 0.0.0.0/0 in_eth0!out_eth1",
		"### tuple ### allow tcp 1;rm 0.0.0.0/0 any 0.0.0.0/0 in",
	}, "\n")
	v6 := "### tuple ### allow tcp 8080 ::/0 any ::/0 in\n"
	rules, skipped := ParseUFWRules(v4, v6)
	var got []string
	for _, r := range rules {
		got = append(got, strings.Join(r.Args(), " "))
	}
	want := []string{
		"allow in proto tcp from any to any port 8080",
		"limit in proto tcp from any to any port 22 comment ssh",
		"allow in on wg0 proto udp from any to any port 5000,5001 comment game-stream",
		"allow in proto udp from 10.2.0.0/16 to 10.1.0.1 port 53",
		"deny in log from 192.0.2.7 to any",
		"allow in from any to any app Demo App",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("szabályok:\n%s\nvárt:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(skipped) != 2 {
		t.Errorf("kihagyott sorok: %v", skipped)
	}
	if s := rules[2].Summary(); s != "allow udp 5000,5001 in wg0 (game-stream)" {
		t.Errorf("összegzés: %q", s)
	}
}
