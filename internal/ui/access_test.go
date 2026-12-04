package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/JByns/t9s/internal/rpc"
)

func testApp(access map[int]clusterAccess) *App {
	return &App{
		rpc:      rpc.New("http://127.0.0.1:9501", "ops", "", true),
		teams:    []string{"operators"},
		access:   access,
		clusters: []rpc.Map{{"cluster_id": 13.0, "cluster_name": "Galera"}, {"cluster_id": 19.0, "cluster_name": "ClickHouse"}},
	}
}

func TestAllowed(t *testing.T) {
	a := testApp(map[int]clusterAccess{13: {exec: true, write: true}, 19: {}})
	backup := Action{Key: "b", Label: "Backup now", Need: NeedExec}
	ack := Action{Key: "a", Label: "Acknowledge", Need: NeedWrite}
	look := Action{Key: "enter", Label: "Nodes", Need: ReadOnly}
	maint := Action{Key: "m", Label: "Maintenance", Need: NeedCmon}

	cases := []struct {
		ac   Action
		row  rpc.Map
		want bool
	}{
		{backup, rpc.Map{"cluster_id": 13.0}, true},
		{backup, rpc.Map{"cluster_id": 19.0}, false},
		{ack, rpc.Map{"cluster_id": 19.0}, false},
		{backup, rpc.Map{"cid": 19.0}, false},       // backup records use "cid"
		{backup, rpc.Map{"cluster_id": 99.0}, true}, // unknown: cmon decides
		{look, rpc.Map{"cluster_id": 19.0}, true},   // reading is always fine
		{maint, rpc.Map{"cluster_id": 19.0}, true},  // cmon decides
	}
	for _, c := range cases {
		got, why := a.allowed(c.ac, c.row)
		if got != c.want {
			t.Errorf("%s on %v: got %v, want %v", c.ac.Label, c.row, got, c.want)
		}
		if !got && !strings.Contains(why, "ops (operators)") {
			t.Errorf("reason should name the user and team: %q", why)
		}
	}
}

func TestDeniedInScope(t *testing.T) {
	a := testApp(map[int]clusterAccess{13: {exec: true, write: true}, 19: {}})
	backup := Action{Need: NeedExec}
	if a.deniedInScope(backup) {
		t.Error("allowed on cluster 13, so the key must not be dimmed in the all-clusters scope")
	}
	a.scope = Scope{ClusterID: 19}
	if !a.deniedInScope(backup) {
		t.Error("denied on cluster 19, so the key must be dimmed in its scope")
	}
}

func TestAccessSummary(t *testing.T) {
	for _, c := range []struct {
		acc  map[int]clusterAccess
		want string
	}{
		{nil, "checking"},
		{map[int]clusterAccess{13: {true, true}, 19: {true, true}}, "full"},
		{map[int]clusterAccess{13: {true, true}, 19: {}}, "partial"},
		{map[int]clusterAccess{13: {}, 19: {}}, "read-only"},
	} {
		if got, _ := testApp(c.acc).accessSummary(); got != c.want {
			t.Errorf("%v: got %s, want %s", c.acc, got, c.want)
		}
	}
}

func TestClusterPath(t *testing.T) {
	for in, want := range map[string]string{"": "/My DB", "/": "/My DB", "/prod": "/prod/My DB", "/prod/": "/prod/My DB"} {
		if got := clusterPath(rpc.Map{"cdt_path": in, "cluster_name": "My DB"}); got != want {
			t.Errorf("cdt_path %q: got %q, want %q", in, got, want)
		}
	}
}

func TestErrText(t *testing.T) {
	if got := errText(errors.New("ObjectNotFound: Access to cluster 19 is denied.")); !strings.Contains(got, "not allowed by ClusterControl") {
		t.Errorf("denial not marked: %q", got)
	}
	if got := errText(errors.New("InvalidRequest: bad")); strings.Contains(got, "not allowed") {
		t.Errorf("other error marked as denial: %q", got)
	}
}
