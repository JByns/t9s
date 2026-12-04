# t9s

**t9s** is a terminal user interface (TUI) client for
[ClusterControl](https://severalnines.com/clustercontrol/). It runs on the
ClusterControl controller and gives operators a full-screen, keyboard-driven
console for the database clusters that controller manages: health, alarms,
jobs, backups, node operations, maintenance, failover, top queries and logs.

```
Controller: ct-jessie-cc1          <0> all                    <enter> Node logs   <m>   Maintenance
Cmon:       https://localhost:9501 <1> Redis Cluster          <t>     Top         <p>   Promote
User:       dba (admins) full      <2> MySQL Galera Cluster   <a>     Alarms      <:>   Command
Clusters:   7 (1 failed)           <3> PostgreSQL Streaming   <s>     Start       </>   Filter
Alarms:     0                      <4> MySQL Replication      <S>     Stop        <d>   Describe
t9s:        0.3.1                  <5> MongoDB Replica        <ctrl-r> Restart    <esc> Back
╔════════════════════════════ nodes(MSSQL_AO_Async)[2] ═════════════════════════════╗
║ CID  CLUSTER         HOST             IP          PORT  TYPE   ROLE       STATUS    ║
║  35  MSSQL_AO_Async  ct-jessie-node4  10.10.16.8  1433  mssql  PRIMARY    Online    ║
║  35  MSSQL_AO_Async  ct-jessie-node5  10.10.16.9  1433  mssql  SECONDARY  Online    ║
╚═══════════════════════════════════════════════════════════════════════════════════╝
 ct-jessie-cc1:/MSSQL_AO_Async/nodes                               ⟳ 5s (0s ago)  full
```

It talks only to the cmon on the machine it runs on, and cmon does the work
on the database nodes. The [diagram in How t9s works](#how-t9s-works) shows
the whole picture, from install to the database nodes.

## What's new

**v0.3.1: a colour for each state**

- Cluster states and node statuses each have their own colour, based on the
  ClusterControl web UI: green operational, red failed, amber degraded, blue
  starting, plus orange (offline, shutting down), violet (recovering), cyan
  (stopped) and grey (unknown). See [State colours](#state-colours).
- Only the state column is coloured, so the table stays easy to read; a failed
  cluster or node still turns the whole row red.
- `install.sh` now says so when your checkout has changes that are not in a
  release yet (it installs the newest release unless Go is installed).

**v0.3.0: permissions come from your ClusterControl user**

- The `--write` option is removed. t9s no longer has a read-only or write mode
  of its own.
- What you can change is exactly what your ClusterControl user may do, as
  granted in ClusterControl **User management** (teams and cluster
  permissions). For example, a user in a team with view-only access to the
  clusters gets `read-only`; a team with full access gets `full`.
- The header shows your user, its team and its access level:
  `User: RW (ReadWrite) full`. The access level also shows at the bottom right.
- Keys you may not use are dimmed. Pressing one explains why, for example
  `not allowed: RO (ReadOnly) has no execute access to CH-Shard (set in User management)`.
- Changes in User management show up within a minute, without restarting t9s.
- Details: [step 7](#7-what-you-can-change-your-clustercontrol-permissions).

**v0.2.0: new name, t9s**

- The tool was renamed from `c9s` to `t9s`: the command, the repository
  (`github.com/JByns/t9s`), the release files and the `T9S_*` environment
  variables. The old repository address still redirects here.

**Upgrading from an older version**

| You have | What to do |
|---|---|
| v0.2.0 | In your `t9s` folder: `git fetch --tags --force && git reset --hard origin/main && sudo ./install.sh` (once, instead of `git pull`, because the repository history was cleaned up). Start `t9s` without `--write`; if a script or alias still passes `--write`, remove it, or t9s stops with `flag provided but not defined: -write`. |
| `c9s` (before v0.2.0) | Clone again: `git clone https://github.com/JByns/t9s.git && cd t9s && sudo ./install.sh`, then remove the old program with `sudo rm /usr/local/bin/c9s` and the old `c9s` folder. Start it as `t9s`. |

---

## Contents

**[What's new](#whats-new)**: changes in v0.3.1, v0.3.0 and v0.2.0, and how to upgrade

**Getting started (follow in order)**

1. [Before you start](#1-before-you-start)
2. [Get t9s](#2-get-t9s)
3. [Install t9s on the controller](#3-install-t9s-on-the-controller)
4. [Start t9s and log in](#4-start-t9s-and-log-in)
5. [Read the screen](#5-read-the-screen)
6. [Your first five minutes: a guided tour](#6-your-first-five-minutes-a-guided-tour)
7. [What you can change: your ClusterControl permissions](#7-what-you-can-change-your-clustercontrol-permissions)

**Task guides**

- [Task 1: Check cluster and node health](#task-1-check-cluster-and-node-health)
- [Task 2: Review and acknowledge alarms](#task-2-review-and-acknowledge-alarms)
- [Task 3: Follow or abort a job](#task-3-follow-or-abort-a-job)
- [Task 4: Create a backup](#task-4-create-a-backup)
- [Task 5: Restore a backup](#task-5-restore-a-backup)
- [Task 6: Start, stop or restart a node](#task-6-start-stop-or-restart-a-node)
- [Task 7: Put a cluster or node in maintenance](#task-7-put-a-cluster-or-node-in-maintenance)
- [Task 8: Promote a replica (failover)](#task-8-promote-a-replica-failover)
- [Task 9: Rolling restart of a cluster](#task-9-rolling-restart-of-a-cluster)
- [Task 10: Find and kill a heavy query](#task-10-find-and-kill-a-heavy-query)
- [Task 11: Read database log files](#task-11-read-database-log-files)

**Reference**

- [How t9s works](#how-t9s-works)
- [How t9s logs in](#how-t9s-logs-in)
- [Views](#views)
- [Keyboard reference](#keyboard-reference)
- [Command-line reference](#command-line-reference)
- [Upgrade and uninstall](#upgrade-and-uninstall)
- [Troubleshooting](#troubleshooting)
- [FAQ](#faq)
- [Development](#development)
- [Limitations and roadmap](#limitations-and-roadmap)

---

# Getting started

## 1. Before you start

t9s runs **on the ClusterControl controller**, the machine where the `cmon`
service runs. You SSH to that machine and start t9s there. It does not run on
a laptop and does not connect to a controller over the network.

Check these on the controller before you install:

| Check | How | You need |
|---|---|---|
| You can SSH to the controller | `ssh root@<controller>` | A shell on the controller |
| cmon is running | `systemctl status cmon` | `active (running)` |
| CPU architecture | `uname -m` | `x86_64` or `aarch64` (the installer picks the right file) |
| git is installed | `git --version` | Any version. Install with `apt install git` or `dnf install git`. |
| A ClusterControl user | Your ClusterControl login name | Its RSA key on the controller, or its password (see [step 4](#4-start-t9s-and-log-in)) |
| Terminal size | Make your terminal window at least 120 × 30 | Smaller windows cut off columns |

## 2. Get t9s

On the controller, clone the repository:

```bash
git clone https://github.com/JByns/t9s.git
cd t9s
```

No GitHub account or login is needed: the repository is public.

To install a specific version instead of the newest code, check out its tag:

```bash
git checkout v0.3.1
```

## 3. Install t9s on the controller

In the `t9s` folder, run the installer:

```bash
sudo ./install.sh
```

The installer picks the right way by itself:

| If the controller has... | The installer... |
|---|---|
| Go (the version in `go.mod` or newer) | Builds t9s from the code you cloned |
| No Go (the usual case) | Downloads the ready-made t9s for this version (the newest release at or before your checkout) and CPU type (`amd64`/`arm64`) from the GitHub release, checks its checksum, and installs it. It uses `gh` if you are logged in, else `curl`. |

You should see something like:

```
==> downloading t9s_linux_amd64.tar.gz for v0.3.1 from github.com/JByns/t9s
==> checksum OK
==> installed /usr/local/bin/t9s (t9s 0.3.1)
==> ready: run  t9s  (what you can change follows your ClusterControl user)
```

The program is installed as `/usr/local/bin/t9s`. To install somewhere else,
set `PREFIX`, for example without root into your home folder:

```bash
PREFIX=$HOME/.local ./install.sh       # installs ~/.local/bin/t9s
```

`make install` does the same as `./install.sh`.

**Check the install:**

```bash
t9s version
```

### Alternative: install a release package

Instead of cloning, you can install a package from the releases page,
**https://github.com/JByns/t9s/releases**:

| File | Use it on |
|---|---|
| `t9s_<version>_linux_amd64.deb` / `t9s_<version>_linux_arm64.deb` | Debian / Ubuntu |
| `t9s_<version>_linux_amd64.rpm` / `t9s_<version>_linux_arm64.rpm` | RHEL / Rocky / Alma / Oracle |
| `t9s_linux_amd64.tar.gz` / `t9s_linux_arm64.tar.gz` | Any Linux (plain binary) |

Download it on the controller and install it, for example:

```bash
curl -fLO https://github.com/JByns/t9s/releases/download/v0.3.1/t9s_0.3.1_linux_amd64.rpm
```

```bash
sudo apt install ./t9s_0.3.1_linux_amd64.deb     # Debian / Ubuntu
sudo dnf install ./t9s_0.3.1_linux_amd64.rpm     # RHEL / Rocky / Alma / Oracle
```

Packages install the program as `/usr/bin/t9s`.

## 4. Start t9s and log in

On the controller, type:

```bash
t9s
```

t9s connects to the cmon on this machine and logs in as a ClusterControl
user. What happens next depends on how the controller is set up for your
Linux user:

**Case A: no questions asked (key login).**
If the controller has a ClusterControl client config for your Linux user
(`~/.s9s/s9s.conf` or `/etc/s9s.conf`) with a user name, and that user's RSA
key at `~/.s9s/<user>.key`, t9s logs in with the key and opens immediately.
This is the usual case for `root` on a controller installed with the standard
installer.

**Case B: t9s asks for your user name and/or password.**
If there is no client config or key, t9s asks:

```
ClusterControl user: admin
Password for admin:
```

Type your ClusterControl login (the same user name and password you use to
sign in to ClusterControl). The password is not shown while you type.

**To log in as a different ClusterControl user**, name it:

```bash
t9s --user alice
```

t9s uses `~/.s9s/alice.key` if it exists, otherwise it asks for alice's
password.

When the login works, the **clusters** view opens. The header shows your user,
its team and what it may change (`full`, `partial` or `read-only`), straight
from your ClusterControl permissions. See [step 7](#7-what-you-can-change-your-clustercontrol-permissions).

If you see an error instead, go to [Troubleshooting](#troubleshooting).

## 5. Read the screen

```
┌─ header ────────────────────────────────────────────────────────────────────────────┐
│ ① controller info            ② cluster scopes    ③ keys for this view     logo      │
├─ main table ────────────────────────────────────────────────────────────────────────┤
│ ④ view(scope)[rows]                                                                  │
│ ⑤ rows, coloured by status                                                           │
├─ footer ────────────────────────────────────────────────────────────────────────────┤
│ ⑥ path bar: controller:/Cluster/node/view/file              ⑦ ⟳ refresh  access    │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

| # | Part | What it tells you |
|---|---|---|
| ① | Controller info | Controller host name, cmon address, your user with its team and access level (`full`, `partial`, `read-only`), number of clusters (and how many failed), number of open alarms (red when above 0), t9s version |
| ② | Cluster scopes | `<0> all` and `<1>`–`<9>` for the first nine clusters by ID. Press the number to show only that cluster in every view. |
| ③ | Keys | The keys that work in the view you are looking at. Keys your user may not use (on any cluster in the scope) are dimmed. |
| ④ | Table title | View name, scope in brackets, row count, and the active filter, e.g. `nodes(MSSQL_AO_Async)[2]` or `jobs(all)[2] </backup>` |
| ⑤ | Rows | In the clusters and nodes views, the **state** column has its own colour per state (see [State colours](#state-colours) below), and a **failed** cluster or node turns the whole row **red**. In other views: **light text** OK, **amber** warning, busy or in maintenance, **red** failed or critical, **dim** completed. The selected row is white on blue. |
| ⑥ | Path bar | Where you are. `ct-jessie-cc1:/MSSQL_AO_Async/ct-jessie-node4/logs` means: controller `ct-jessie-cc1`, cluster `MSSQL_AO_Async`, node `ct-jessie-node4`, view `logs`. Spaces in cluster names show as `_`. |
| ⑦ | Status | The refresh interval, how long ago the data was loaded, and your access level. Messages such as `job 1234 created` appear here for a few seconds. |

The table refreshes on its own every 5 seconds.

### State colours

Cluster states (clusters view, `STATE`) and node statuses (nodes view,
`STATUS`) follow the ClusterControl web UI's colours: green is operational, red
is failed, amber is degraded and blue is starting. States that the web UI shows
in the same colour get their own shade in t9s, so each is easy to recognise.

| Colour | Cluster state | Node status | Meaning |
|---|---|---|---|
| Green | `STARTED` | `Online` | Working normally |
| Red (whole row) | `FAILURE` | `Failed` | Failed: needs attention |
| Orange | `SHUTTING_DOWN` | `OffLine` | Going down / not reachable |
| Amber | `DEGRADED` | | Working, but some nodes have a problem |
| Violet | `RECOVERING` | `Recovery` | ClusterControl is recovering it |
| Blue | `STARTING` | | Starting up |
| Cyan | `STOPPED` | `ShutDown` | Stopped on purpose |
| Grey | `NOT_STARTED`, `UNKNOWN`, `MGMD_NO_CONTACT` | `Unknown` | State not known |

t9s uses the Severalnines colours: a dark navy background, pink for keys and
headings, and a magenta path bar. It sets its own background, so it looks the
same and stays readable whatever your terminal theme is. A terminal with
true-colour support (most modern terminals; `COLORTERM=truecolor`) shows the
exact colours; others show the nearest match.

## 6. Your first five minutes: a guided tour

Follow these steps once to learn everything you need. Nothing here changes
your clusters. Watch the path bar at the bottom after each step.

| Step | Press | What happens | Path bar shows |
|---|---|---|---|
| 1 | (start) `t9s` | The clusters view lists every cluster | `ct-jessie-cc1:/clusters` |
| 2 | `↓` / `↑` | Move the highlight between rows | |
| 3 | `enter` on a cluster | Opens the nodes of that cluster | `ct-jessie-cc1:/MSSQL_AO_Async/nodes` |
| 4 | `enter` on a node | Opens the log files collected from that node | `ct-jessie-cc1:/MSSQL_AO_Async/ct-jessie-node4/logs` |
| 5 | `esc` | Goes back one step (to nodes) | `ct-jessie-cc1:/MSSQL_AO_Async/nodes` |
| 6 | `d` on a node | Shows everything cmon knows about that node (raw data). `esc` closes it. | |
| 7 | `0` | Scope back to all clusters | |
| 8 | `:` then type `jobs` and `enter` | Opens the jobs view | `ct-jessie-cc1:/jobs` |
| 9 | `/` then type `backup` and `enter` | Shows only rows that contain "backup". The table title shows the filter, e.g. `jobs(all)[2] </backup>`. | |
| 10 | `esc` | Clears the filter (press `esc` again to go back) | |
| 11 | `2` (any number from the header) | Every view now shows only that cluster | `ct-jessie-cc1:/MySQL_Galera_Cluster/jobs` |
| 12 | `:alarms`, `:backups`, `:top` | Jump to other views the same way | |
| 13 | `?` | Help page with all keys. `esc` closes it. | |
| 14 | `ctrl-c` (or `:q`) | Quit | |

That is the whole navigation model:

- **`enter` goes deeper, `esc` goes back.**
- **`:` jumps to any view**, **`/` filters**, **`0`–`9` picks a cluster**.
- **`d` shows the details** of any row.

## 7. What you can change: your ClusterControl permissions

t9s has no write mode of its own. What you can do is exactly what your
ClusterControl user may do, as set in ClusterControl **User management**
(users, teams and their cluster permissions). An admin changes them there, not
in t9s.

| Your user | Header shows | What you can do in t9s |
|---|---|---|
| In the `admins` team | `full` | Every action on every cluster |
| Allowed to change some clusters only | `partial` | Actions on those clusters; the others are view-only |
| Allowed to view only | `read-only` | Look at everything you can see; no changes |

How t9s applies it:

1. **At start, t9s asks cmon what your user may do on each cluster** and asks
   again every minute, so a change in User management shows up without a
   restart.
2. **Keys you cannot use are dimmed** in the header for the current scope.
3. **If you press one anyway**, nothing is sent and the status line says why,
   for example:

   ```
   not allowed: ops (operators) has no execute access to ClickHouse (set in User management)
   ```

4. **cmon checks every request again.** If it refuses, t9s shows
   `not allowed by ClusterControl: ...`.

| Action | Permission it needs on the cluster |
|---|---|
| Jobs: backup, restore, start, stop, restart, promote, rolling restart; abort job; kill query | execute |
| Acknowledge alarm | write |
| Maintenance on/off | checked by cmon when you press it |
| Everything else (views, logs, describe) | view |

Every change, whoever runs it:

1. **Asks first.** A red **confirm** box shows what will happen. **Cancel** is
   highlighted first. Press `→` to highlight **OK** and `enter` to go ahead, or
   `enter` on **Cancel** (or `esc`) to stop.
2. **Needs the name typed when risky.** Stop node, promote, rolling restart and
   restore ask you to type the node or cluster name exactly. If it does not
   match, nothing happens and the status says `not confirmed`.
3. **Runs as a ClusterControl job or request**, recorded in the ClusterControl
   job list and audit log under your user.
4. **Opens the job's live log** right after it starts, so you can watch it.
   Press `esc` to leave the log; the job keeps running.

Tip: for people who should only watch, give them a ClusterControl user without
change permissions. t9s then shows `read-only` for them.

---

# Task guides

Each guide lists the exact keys. Steps marked **(change)** change something,
so your ClusterControl user needs permission for them (see
[step 7](#7-what-you-can-change-your-clustercontrol-permissions)).

## Task 1: Check cluster and node health

1. Start `t9s`. The **clusters** view opens.
2. Look at each row:
   - `STATE`: `STARTED` is healthy; `DEGRADED` or `FAILURE` need attention (shown in red/orange).
   - `NODES`: how many nodes are up out of the total.
   - `ALARMS`: critical/warning alarm counts.
   - `MAINT`: whether maintenance is active.
   - `RECOVERY`: whether automatic recovery is on.
3. Press `enter` on a cluster to see its **nodes**:
   - `ROLE`: primary/master, replica/slave, and so on.
   - `STATUS`: `Online`, `ShutDown`, `Failed`, `OffLine`.
   - `MESSAGE`: cmon's latest message for the node.
4. Press `d` on any cluster or node for the full details.

## Task 2: Review and acknowledge alarms

1. Type `:alarms` and `enter`. The header's **Alarms** count shows the total.
2. Read `SEVERITY`, `HOST`, `TITLE` and `MESSAGE`. Press `d` for full details.
3. **(change)** To acknowledge (ignore) an alarm: select it and press `a`, then
   choose **OK**. The alarm leaves the list on the next refresh.

Shortcut: on a cluster or node row, `a` opens the alarms for just that cluster
or node.

## Task 3: Follow or abort a job

1. Type `:jobs` and `enter`. Newest jobs are at the top, with `STATUS` and `%`
   progress.
2. Press `enter` on a job to open its **live log**. It keeps updating while the
   job runs and scrolls to the newest line. Press `esc` to go back.
3. **(change)** To abort a running job: select it and press `ctrl-k`, then
   **OK**. Jobs that already finished cannot be aborted.

Shortcut: on a cluster row, `j` opens the jobs of that cluster.

## Task 4: Create a backup

**(change)**

1. Open `:clusters`, select the cluster, and press `b`.
   (Or in `:backups`, select any backup of that cluster and press `c`.)
2. A **create backup** form opens:
   - **Method:** filled in for the cluster type
     (`xtrabackupfull` for MySQL/Percona, `mariabackupfull` for MariaDB,
     `pg_basebackup` for PostgreSQL, `mongodump` for MongoDB, `mssqlfull` for
     SQL Server). Change it if you need a different method.
   - **Backup host:** `auto` lets ClusterControl choose, or pick a node.
   - **Directory:** where the backup is stored on the host
     (default `/root/backups`).
3. Use `↓`/`↑` (or `tab`) to move between fields, then highlight **Create**
   and press `enter`.
4. The status shows `job <id> created` and the backup job's live log opens.
5. When it finishes, the backup appears in `:backups` with status `Completed`.

## Task 5: Restore a backup

**(change)** Restore overwrites the data on the cluster. Be sure you have the
right backup.

1. Type `:backups` and `enter`. Optionally press a number to show one cluster.
2. Select a backup whose `STATUS` is `Completed`. Check `AGE`, `METHOD` and
   `SIZE`, and press `d` for details.
3. Press `r`.
4. The confirm box asks you to **type the cluster name**. Type it exactly and
   choose **OK**.
5. The restore job's live log opens. Follow it until it finishes.

## Task 6: Start, stop or restart a node

**(change)**

1. Open the nodes: `enter` on a cluster, or `:nodes`.
2. Select the node.
3. Press:
   - `s` to **start** it, then **OK**.
   - `S` (shift-s) to **stop** it. Type the node's name exactly as shown in the `HOST` column, then **OK**.
   - `ctrl-r` to **restart** it, then **OK**.
4. The job's live log opens. Back in `:nodes`, the `STATUS` column updates
   within a few seconds.

## Task 7: Put a cluster or node in maintenance

**(change)** Maintenance holds alarms and automatic recovery for a time, so
planned work does not raise alerts or trigger failover.

To start maintenance:

1. Select a cluster in `:clusters` or a node in `:nodes`.
2. Press `m`. A **maintenance** form opens:
   - **Duration (minutes):** default `60`.
   - **Reason:** default `maintenance from t9s`; write what you are doing.
3. Choose **Start**. The `MAINT` column shows `yes`.

To end maintenance early:

- Select the same cluster or node and press `m` again, then **OK**; or
- Open `:maintenance`, select the period and press `ctrl-d`, then **OK**.

`:maintenance` lists all periods with `TARGET`, `ACTIVE`, `FROM`, `UNTIL`,
`USER` and `REASON`.

## Task 8: Promote a replica (failover)

**(change)** The selected replica becomes the primary; the current primary is
demoted.

1. Open the nodes of the cluster (`enter` on the cluster).
2. Select a **replica** node (not the current primary; t9s refuses that).
3. Press `p`.
4. Type the node's name exactly as shown in the `HOST` column, and choose **OK**.
5. Follow the job's live log. Back in `:nodes`, the `ROLE` column shows the
   new primary.

## Task 9: Rolling restart of a cluster

**(change)** ClusterControl restarts the nodes one at a time, so the cluster
stays available.

1. In `:clusters`, select the cluster.
2. Press `ctrl-r`.
3. Type the cluster name to confirm, and choose **OK**.
4. Follow the job's live log until every node is back.

## Task 10: Find and kill a heavy query

1. Type `:top` and `enter` (or `t` on a cluster or node). Running queries are
   listed with the longest-running active ones first. `TIME` is seconds
   running, `QUERY` is the statement.
2. Type `:queries` to see the top query digests over time: `COUNT`, average
   and maximum wait, and the statement pattern. This finds the statements that
   cost the most overall.
3. **(change)** To kill a running query: in `:top`, select it and press
   `ctrl-k`. The confirm box shows the PID, node and query. Choose **OK**.

## Task 11: Read database log files

1. Type `:logs` and `enter` for all log files cmon has collected from the
   nodes (for example `mysqld.log`, `postgresql-*.log`), with `HOST`, `FILE`,
   `SIZE` and when it was collected.
   Shortcut: `enter` on a node, or `l` on a cluster, opens just its logs.
2. Press `enter` on a file to read it. t9s shows the last 2000 lines, colours
   errors red and warnings yellow, and keeps following the file while it is
   open. The path bar shows the file name.
3. Use `↑`/`↓`/`PgUp`/`PgDn` to scroll and `esc` to go back.
4. `:events` shows the cmon cluster log (controller events).

If a cluster has no files in `:logs`, cmon has not collected log files for it
(log collection is off, or not supported for that database type).

---

# Reference

## How t9s works

```
                ┌──────────────────────────────────────────┐
                │ github.com/JByns/t9s                     │
                │ source code + release binaries           │
                └────────────────────┬─────────────────────┘
                                     │ ① git clone + sudo ./install.sh
                                     ▼   (build with Go, or download)
 you ──ssh──▶ ┌──────────────── ClusterControl controller ───────────────────┐
              │                                                              │
              │  ┌────────────────────┐  ③ log in       ┌─────────────────┐  │
              │  │ t9s                │ ──────────────▶ │ cmon            │  │
              │  │ /usr/local/bin/t9s │                 │ RPC v2 API      │  │
              │  │                    │  ④ views        │ 127.0.0.1:9501  │  │
              │  │ clusters, nodes,   │ ◀─────────────▶ │                 │  │ ⑥ SSH / SQL  ┌──────────┐
              │  │ jobs, alarms,      │   every 5 s     │                 │ ─┼────────────▶ │ DB nodes │
              │  │ backups, logs ...  │                 │                 │  │              │ (every   │
              │  │                    │  ⑤ actions      │                 │  │              │ cluster) │
              │  │                    │ ──────────────▶ │ runs each as a  │  │              └──────────┘
              │  └─────────▲──────────┘   if allowed    │ job → job list, │  │
              │            │ ② reads at start           │ audit log       │  │
              │  ┌─────────┴──────────────────────┐     └─────────────────┘  │
              │  │ ~/.s9s/s9s.conf or             │                          │
              │  │   /etc/s9s.conf  user, address │                          │
              │  │ ~/.s9s/<user>.key  key login   │                          │
              │  │ else password / $CC_PASSWORD   │                          │
              │  └────────────────────────────────┘                          │
              └──────────────────────────────────────────────────────────────┘
```

1. **Install.** You clone the repository on the controller and run
   `install.sh`. It builds t9s with Go, or downloads the release binary, and
   puts it in `/usr/local/bin`.
2. **Find the login.** When you start `t9s`, it reads the ClusterControl
   client config for the user and cmon address, and uses the user's key if
   there is one. Without them it asks for a user name and password.
3. **Log in.** t9s logs in to the cmon on the same machine as a normal
   ClusterControl user.
4. **Show views.** Each view is a table that t9s fills from cmon's RPC v2 API
   and refreshes every 5 seconds.
5. **Run actions.** Every change, such as a restart, backup or failover, is
   sent to cmon as a job. cmon runs it only if your ClusterControl user has
   permission. It shows in the job list and the audit log like any other
   ClusterControl job.
6. **Reach the databases.** cmon, not t9s, connects to the database nodes and
   does the work. t9s never logs in to a database node itself.

Some details:

- t9s is a single static Go binary. It has no agent, no database and no
  server side of its own, and it writes no files.
- It talks only to the **local cmon** through the ClusterControl RPC v2 API.
  It refuses to start if the configured cmon address is not this machine. It
  never logs in to database nodes itself.
- It logs in as a normal **ClusterControl user** and sees exactly what that
  user is allowed to see (its teams and cluster permissions).
- Each view is a table filled by RPC calls (for example `getAllClusterInfo`,
  `getJobInstances`, `getAlarms`, `getBackups`) and refreshed every 5 seconds.
- Every change (restart, backup, promote...) is sent to cmon as a regular
  **job**, recorded in ClusterControl's job list and audit log.

## How t9s logs in

t9s always connects to the cmon on the machine it runs on and works out the
rest like this:

| Setting | Taken from (first that is set) |
|---|---|
| cmon address | `controller=` in the client config, else `https://127.0.0.1:9501`. Must be this machine. |
| User | `--user`, else `cmon_user=` in the client config, else asked at start |
| Key | `--key`, else `~/.s9s/<user>.key` if it exists |
| Password (only without a key) | `$CC_PASSWORD`, else asked at a hidden prompt |

The client config is the ClusterControl client configuration on the
controller: `~/.s9s/s9s.conf` of the Linux user running t9s, then
`/etc/s9s.conf`. t9s only reads it. Example:

```ini
[global]
cmon_user=admin
controller=https://localhost:9501
```

| Method | How it works |
|---|---|
| RSA key | cmon sends a challenge and t9s signs it with the user's private key. No password is sent or asked for. |
| Password | t9s sends the user name and password once to log in. |

The session lives in memory only and ends when you quit. If cmon expires it,
t9s logs in again on its own.

Key login needs the user's RSA key pair registered in ClusterControl, with the
private key at `~/.s9s/<user>.key` on the controller. See the ClusterControl
user management documentation.

## Views

Open a view with `:` and its name or alias. Add a cluster ID to scope it, for
example `:jobs 35`.

| View | Aliases | Shows | Columns |
|---|---|---|---|
| `clusters` | `cl` | All clusters | ID, NAME, TYPE, VENDOR, STATE, NODES, ALARMS (critical/warning), MAINT, RECOVERY, STATUS |
| `nodes` | `no` | Database nodes (controller and monitoring hosts left out) | CID, CLUSTER, HOST, IP, PORT, TYPE, ROLE, STATUS, VERSION, MAINT, MESSAGE |
| `jobs` | `jo` | Recent cmon jobs | ID, CID, STATUS, %, TITLE, USER, AGE, MESSAGE |
| `alarms` | `al` | Open alarms | ID, CID, SEVERITY, COMPONENT, HOST, TITLE, AGE, MESSAGE |
| `backups` | `bk` | Backup records | ID, CID, STATUS, METHOD, HOST, STORAGE, SIZE, ENC, AGE, TITLE |
| `logs` | `lo` | Database log files collected from the nodes | CID, HOST, PORT, FILE, SIZE, COLLECTED |
| `events` | `ev`, `clusterlog` | The cmon cluster log | AGE, CID, SEVERITY, COMPONENT, MESSAGE |
| `top` | `processes`, `pr`, `ps` | Running database processes, active and longest first | CID, NODE, PID, USER, DB, COMMAND, TIME, STATE, QUERY |
| `queries` | `qu` | Top query digests | CID, NODE, DB, COUNT, wait times, QUERY |
| `maintenance` | `maint`, `ma` | Maintenance periods | CID, TARGET, ACTIVE, FROM, UNTIL, USER, REASON |

After `enter` on a node, the `logs`, `top` and `alarms` views show only that
node.

## Keyboard reference

### Everywhere

| Key | Action |
|---|---|
| `↑` `↓` `PgUp` `PgDn` `Home` `End` | Move in tables and text |
| `enter` | Drill down, or the view's main action |
| `esc` | Clear the filter; press again to go back; closes boxes and pages |
| `:` | Command prompt (see below) |
| `/` | Filter the rows of the current view by text |
| `0`–`9` | Scope: all clusters, or cluster N from the header |
| `d` | Details of the selected row |
| `R` | Refresh now |
| `?` | Help |
| `ctrl-c` | Quit |

In confirm boxes and forms: `←`/`→` move between the buttons, `↑`/`↓` (or
`tab`/`shift-tab`) move between fields and buttons, `enter` presses the
highlighted button, `esc` cancels. **Cancel** is highlighted first, so pressing
`enter` straight away never changes anything.

### Commands (`:`)

| Command | Action |
|---|---|
| `:<view>` | Open a view: `cl`, `no`, `jo`, `al`, `bk`, `lo`, `ev`, `top`, `qu`, `maint` |
| `:<view> <cluster-id>` | Open a view for one cluster, for example `:nodes 35` |
| `:help` | Help |
| `:q` | Quit |

### Per view

| View | Key | Action | Permission needed |
|---|---|---|---|
| clusters | `enter` | Nodes of the cluster | |
| | `l` / `j` / `a` / `t` | Logs / Jobs / Alarms / Top for the cluster | |
| | `b` | Backup now | execute |
| | `m` | Maintenance on/off | checked by cmon |
| | `ctrl-r` | Rolling restart | execute |
| nodes | `enter` | Log files of the node | |
| | `t` / `a` | Top / Alarms for the node | |
| | `s` / `S` / `ctrl-r` | Start / Stop / Restart | execute |
| | `m` | Maintenance on/off | checked by cmon |
| | `p` | Promote replica | execute |
| jobs | `enter` | Follow the live job log | |
| | `ctrl-k` | Abort job | execute |
| alarms | `a` | Acknowledge | write |
| backups | `c` | Create backup | execute |
| | `r` | Restore backup | execute |
| logs | `enter` | View the file (follows live) | |
| top | `ctrl-k` | Kill query | execute |
| maintenance | `ctrl-d` | End maintenance | checked by cmon |

## Command-line reference

```
t9s [flags]                 open the UI
t9s rpc <path> <op> [json]  send one raw RPC v2 call to the local cmon and print the reply
t9s version                 print the version
```

| Flag | Default | Meaning |
|---|---|---|
| `--user` | `cmon_user` from the client config | ClusterControl user |
| `--key` | `~/.s9s/<user>.key` | RSA key for key login |
| `--refresh` | `5s` | How often views refresh, e.g. `--refresh 10s` |

| Environment variable | Meaning |
|---|---|
| `CC_PASSWORD` | Password for password login (skips the prompt) |
| `T9S_ASCII` | Set to `1` to keep your terminal locale as it is (see Troubleshooting) |
| `T9S_CONTROLLER` | Development only: another cmon URL on this machine, such as the mock |

`t9s rpc` prints what cmon returns, which helps when reporting a problem:

```bash
t9s rpc /v2/clusters/ getAllClusterInfo '{"with_hosts":true}'
t9s rpc /v2/alarm/ getAlarms '{"cluster_id":35}'
```

## Upgrade and uninstall

**Upgrade** (installed with `install.sh`): in your `t9s` folder, get the new
code and run the installer again. Coming from v0.2.0 or from `c9s`? See
[What's new](#whats-new) first.

```bash
cd t9s
git pull
sudo ./install.sh
t9s version
```

Pulling alone does not change the installed program; `./install.sh` does.

**Upgrade** (installed from a package): install the new release package the
same way; the package manager replaces the old version.

**Uninstall:**

```bash
sudo apt remove t9s        # Debian / Ubuntu
sudo dnf remove t9s        # RHEL / Rocky / Alma / Oracle
sudo rm /usr/local/bin/t9s # installed with install.sh or the plain binary
```

t9s keeps no files of its own, so nothing else needs cleaning up.

## Troubleshooting

| Message or symptom | Cause and fix |
|---|---|
| `install.sh`: `could not download ...` | The controller cannot reach github.com (no internet access or a proxy is needed). Copy a release file in by hand ([alternative](#alternative-install-a-release-package)), or set `https_proxy` and run `sudo ./install.sh` again. |
| `install.sh`: `cannot write to /usr/local/bin` | Run it with `sudo`, or use `PREFIX=$HOME/.local ./install.sh`. |
| `install.sh`: `this checkout has changes newer than the vX release` | `git pull` brought changes that are not released yet. Without Go, `install.sh` installs the newest release. Wait for the next release, or install Go to build the newest code. |
| `install.sh`: `this checkout has no release tag` | You cloned without tags or are on a branch with no release yet. Run `git fetch --tags`, or `git checkout v0.3.1`. |
| `t9s: command not found` | Not installed, or its folder is not in your `PATH`. Repeat [step 3](#3-install-t9s-on-the-controller). |
| `controller ... is not this machine` | The client config points at another host. t9s only runs on the controller: SSH to it and run t9s there. |
| `cannot reach cmon at ...` | You are not on the controller, or cmon is stopped. Check `systemctl status cmon`; start it with `systemctl start cmon`. |
| `login as ... failed` | Wrong user, key or password. Try `t9s --user <name>` and type the password. If key login fails, check that `~/.s9s/<user>.key` is the key registered for that user in ClusterControl. |
| Boxes and lines draw as `?` | The terminal locale is not UTF-8 (common over SSH). t9s switches to `C.UTF-8` on its own; if your terminal really cannot show UTF-8, set `T9S_ASCII=1`. |
| Columns are cut off | Make the terminal window at least 120 × 30. |
| `not allowed: <user> has no execute/write access to <cluster>` | Your ClusterControl user may not do this on that cluster. Ask a ClusterControl admin to grant it in User management. t9s picks up the change within a minute. |
| `not allowed by ClusterControl: ...` | cmon refused the request for your user. Same fix as above. |
| `flag provided but not defined: -write` | `--write` was removed: start `t9s` without it. What you can change now follows your ClusterControl permissions. |
| `not confirmed` | The name you typed in the confirm box did not match. Nothing was changed. |
| `only completed backups can be restored` | Pick a backup whose status is `Completed`. |
| `:logs` is empty for a cluster | cmon has not collected log files for it (log collection is off, or not supported for that database type). |
| A view is empty but you expect data | Press `R` to refresh. If still empty, run the matching `t9s rpc ...` call and include its output when reporting the problem. |
| The screen looks broken after resizing | Press `R`, or quit and start again. |

## FAQ

**Can I run t9s from my laptop?**
No. t9s runs on the ClusterControl controller. SSH to the controller and run
it there.

**Is it safe to run on production?**
Yes. It can do only what your ClusterControl user may do. Every change asks
for confirmation and runs as a normal ClusterControl job. For people who should
only watch, use a ClusterControl user without change permissions.

**Does it need its own user or password?**
No. It uses your ClusterControl user and its permissions.

**Can several people use it at the same time?**
Yes. Each person runs their own t9s session on the controller; each logs in
separately.

**Does it store anything?**
No. It writes no files, and the login session ends when you quit.

**Why are some keys dimmed?**
Your ClusterControl user may not use them on the clusters you are looking at.
They stay listed so you can see what exists; pressing one only shows why it is
not allowed.

## Development

```
.
├── main.go                  flags, subcommands, login
├── internal/rpc             cmon RPC v2 client (password and key login, re-login)
├── internal/config          finds the local cmon, user and key (client config)
├── internal/ui
│   ├── app.go               layout, header, path bar, keys, refresh loop
│   ├── resources.go         views: RPC calls and columns
│   └── actions.go           per-view actions, forms, confirmations, job logs
└── cmd/mockcmon             fake controller for local testing
```

**Build from source** (needs Go, the version in `go.mod`, and `make`):

```bash
git clone https://github.com/JByns/t9s.git
cd t9s
make build           # ./bin/t9s for this machine
make linux           # bin/t9s-linux-amd64 and bin/t9s-linux-arm64
make test            # go vet + unit tests
```

`make install` runs `install.sh`, which builds with your Go. To try a build on
a controller without Go, copy it there:

```bash
scp bin/t9s-linux-amd64 root@<controller>:/usr/local/bin/t9s
```

**Try every action safely with the mock controller.** It is a fake cmon on
`127.0.0.1:9501` with nine clusters, one or more in each cluster and node
state, so every [state colour](#state-colours) shows. It keeps state for jobs,
maintenance and alarms. It works on Linux
or macOS:

```bash
make mock            # terminal 1: fake cmon on http://127.0.0.1:9501
make dev             # terminal 2: t9s against the mock as admin (all rights)
make dev MOCK_USER=ops     # rights on clusters 13 and 16 only
make dev MOCK_USER=viewer  # read-only
```

**Adding a view:** add a `Resource` in `internal/ui/resources.go` with its
name, aliases, columns and a `Fetch` function that makes the RPC call. Add keys
for it in `actionsFor` in `internal/ui/actions.go`. Use `t9s rpc` on a real
controller first to learn the field names.

**Releasing:** push a tag such as `v0.3.1`. GitHub Actions runs the tests,
then GoReleaser builds the `.tar.gz`, `.deb` and `.rpm` files and attaches
them to the GitHub release.

## Limitations and roadmap

- Changes have been tested against the mock controller. Test write actions on
  a non-production controller before relying on them.
- Views poll every few seconds; cmon's event stream (push updates) is not used
  yet.
- Not yet covered: deploying or importing clusters, adding or removing nodes,
  user and team management, configuration editing, load balancer views.
