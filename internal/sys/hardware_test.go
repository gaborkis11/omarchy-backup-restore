package sys

import "testing"

func TestSatisfiesMonitors(t *testing.T) {
	src := Hardware{BoardVendor: "Acme", BoardName: "X1", Monitors: []string{"Demo A 1", "Demo B 2"}}
	same := Hardware{BoardVendor: "Acme", BoardName: "X1", Monitors: []string{"Demo A 1", "Demo B 2"}}
	other := Hardware{BoardVendor: "Acme", BoardName: "X1", Monitors: []string{"Demo A 1"}}
	if !same.Satisfies("monitors", src) || other.Satisfies("monitors", src) {
		t.Error("monitor-egyezés")
	}
	// an old backup without monitors falls back to the same board
	old := Hardware{BoardVendor: "Acme", BoardName: "X1"}
	if !other.Satisfies("monitors", old) || (Hardware{BoardName: "Y"}).Satisfies("monitors", old) {
		t.Error("tartalék: ugyanaz az alaplap")
	}
	if !SoftHardware("monitors") || !SoftHardware("same-board") || SoftHardware("nvidia") || SoftHardware("bt:AA") {
		t.Error("puha címkék")
	}
}
