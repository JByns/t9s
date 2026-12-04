package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/rivo/tview"

	"github.com/JByns/t9s/internal/rpc"
)

// What the logged-in user may change comes from ClusterControl itself: the
// user's teams and the permissions set in User management. t9s asks cmon
// (checkAccess on each cluster) so it can dim the keys the user cannot use
// and explain why. cmon still checks every request on its own, so this is
// only a convenience, never the security boundary.

// Right is the ClusterControl permission an action needs on its cluster.
type Right byte

const (
	ReadOnly  Right = 0   // only reads: always allowed
	NeedExec  Right = 'x' // runs a job, kills a query: execute access
	NeedWrite Right = 'w' // changes settings such as alarms: write access
	NeedCmon  Right = 'c' // changes something, cmon decides (no per-cluster check)
)

// accessRecheck is how often the cluster permissions are asked again, so a
// change in User management shows up without restarting t9s.
const accessRecheck = 60 * time.Second

type clusterAccess struct{ exec, write bool }

// clusterPath is the cluster's object path in the ClusterControl tree.
func clusterPath(cl rpc.Map) string {
	dir := rpc.Str(cl, "cdt_path")
	if dir == "" {
		dir = "/"
	}
	if !strings.HasSuffix(dir, "/") {
		dir += "/"
	}
	return dir + rpc.Str(cl, "cluster_name")
}

// fetchAccess asks cmon which clusters the user may change. Clusters whose
// answer is not known (cmon error) are left out and treated as allowed.
func fetchAccess(c *rpc.Client, clusters []rpc.Map) map[int]clusterAccess {
	out := map[int]clusterAccess{}
	for _, cl := range clusters {
		path := clusterPath(cl)
		x, xerr := c.CheckAccess(path, "x")
		w, werr := c.CheckAccess(path, "w")
		if xerr != nil || werr != nil {
			continue
		}
		out[cid(cl)] = clusterAccess{exec: x, write: w}
	}
	return out
}

// loadUser reads the user's teams once, for the header.
func (a *App) loadUser() {
	u, err := a.client().WhoAmI()
	if err != nil {
		return
	}
	var teams []string
	for _, g := range rpc.List(u, "groups") {
		teams = append(teams, rpc.Str(g, "group_name"))
	}
	a.tv.QueueUpdateDraw(func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.teams = teams
		a.renderHeader()
	})
}

// refreshAccess re-checks the permissions when they are old or the cluster
// list changed. Called from the refresh goroutine.
func (a *App) refreshAccess(c *rpc.Client, clusters []rpc.Map) {
	a.mu.Lock()
	stale := time.Since(a.accessAt) > accessRecheck || len(a.access) != len(clusters)
	if stale {
		a.accessAt = time.Now() // one check at a time
	}
	a.mu.Unlock()
	if !stale || len(clusters) == 0 {
		return
	}
	acc := fetchAccess(c, clusters)
	a.tv.QueueUpdateDraw(func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.access = acc
		a.renderHeader()
		a.renderFooter()
	})
}

// rowClusterID finds the cluster a table row belongs to.
func rowClusterID(r rpc.Map) int {
	if id := cid(r); id != 0 {
		return id
	}
	return int(num(r["cid"])) // backup records
}

// allowed says whether the user may run the action on the row's cluster.
// Unknown permissions count as allowed: cmon has the last word.
func (a *App) allowed(ac Action, row rpc.Map) (bool, string) {
	if ac.Need != NeedExec && ac.Need != NeedWrite {
		return true, ""
	}
	id := rowClusterID(row)
	ca, known := a.access[id]
	if id == 0 || !known {
		return true, ""
	}
	if (ac.Need == NeedExec && ca.exec) || (ac.Need == NeedWrite && ca.write) {
		return true, ""
	}
	kind := map[Right]string{NeedExec: "execute", NeedWrite: "write"}[ac.Need]
	return false, fmt.Sprintf("not allowed: %s has no %s access to %s (set in User management)",
		a.userLabel(), kind, a.clusterName(id))
}

// deniedInScope says whether the action is denied on every cluster of the
// current scope, to dim its key in the header.
func (a *App) deniedInScope(ac Action) bool {
	if ac.Need != NeedExec && ac.Need != NeedWrite {
		return false
	}
	ids := []int{a.scope.ClusterID}
	if a.scope.ClusterID == 0 {
		ids = ids[:0]
		for _, cl := range a.clusters {
			ids = append(ids, cid(cl))
		}
	}
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if ok, _ := a.allowed(ac, rpc.Map{"cluster_id": id}); ok {
			return false
		}
	}
	return true
}

// accessSummary is the short access level shown in the header and footer:
// "full", "partial" or "read-only", with its colour tag.
func (a *App) accessSummary() (string, string) {
	if len(a.access) == 0 {
		return "checking", tagDim
	}
	full, none := 0, 0
	for _, ca := range a.access {
		switch {
		case ca.exec && ca.write:
			full++
		case !ca.exec && !ca.write:
			none++
		}
	}
	switch {
	case full == len(a.access):
		return "full", tagOK
	case none == len(a.access):
		return "read-only", tagLabel
	}
	return "partial", tagWarn
}

// userLabel is "user (team, team)".
func (a *App) userLabel() string {
	u := a.rpc.User
	if len(a.teams) > 0 {
		u += " (" + strings.Join(a.teams, ", ") + ")"
	}
	return u
}

// errText turns a cmon error into a status-line message; refusals from the
// permission checks get a clear prefix.
func errText(err error) string {
	msg := tview.Escape(err.Error())
	if strings.Contains(strings.ToLower(msg), "denied") || strings.HasPrefix(msg, "AccessDenied") {
		return "[" + tagWarn + "]not allowed by ClusterControl: " + msg
	}
	return "[" + tagBad + "]" + msg
}
