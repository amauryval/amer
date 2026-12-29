package realtime

import (
	"github.com/coder/websocket"

	"github.com/amauryval/amer/internal/schema"
)

// byTableNames reports a connection going by the names of the tables: that of /api, or of the current
// version of the API.
func byTableNames(current *schema.Schema, version string) bool {
	_, standing := current.Named(version)
	return version == "" || standing == schema.CurrentVersion
}

// realName is the table of a name of the connection, false when its version gives no such name.
func realName(current *schema.Schema, version, name string) (string, bool) {
	if byTableNames(current, version) {
		return name, true
	}
	served, ok := current.ServedVersion(version)
	if !ok {
		return "", false
	}
	table, ok := served.Table(name)
	return table.Table, ok
}

// followedAs is the name under which the connection follows a table, if it does.
func (c *connection) followedAs(current *schema.Schema, table string) (string, bool) {
	name := table
	if !byTableNames(current, c.version) {
		served, ok := current.ServedVersion(c.version)
		if !ok {
			return "", false
		}
		as, ok := served.Serving(table)
		if !ok {
			return "", false
		}
		name = as.Name
	}
	return name, c.following[name]
}

// revised is changed for a connection going by a version: one whose version is gone is closed, for
// the client to try again later, and one whose version changed is signalled all it follows.
func (c *connection) revised(current *schema.Schema, tables []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	served, standing := current.Named(c.version)
	if !served.On {
		c.endLocked(websocket.StatusGoingAway, "version")
		return
	}
	if standing == schema.CurrentVersion {
		c.changedLocked(tables)
		return
	}
	// No table touched is a change of the versions. Nothing was seen of one followed while current,
	// whose names its freeze keeps.
	if len(tables) == 0 && c.seen.On && !c.seen.Equal(served.VersionContent) {
		for name := range c.following {
			c.markLocked(name)
		}
	}
	c.seen = served.VersionContent
	for _, table := range tables {
		if name, followed := c.followedAs(current, table); followed {
			c.markLocked(name)
		}
	}
}
