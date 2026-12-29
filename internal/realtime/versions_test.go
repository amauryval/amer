package realtime

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func setupV1(table, title string) schema.Version {
	return schema.Version{Name: "v1", VersionContent: schema.VersionContent{On: true, Tables: []schema.VersionTable{
		{Name: "a", Table: table, Allows: schema.Operations(), Fields: []schema.VersionField{{Name: title, Field: "heading"}}},
		{Name: "b", Table: "notes", Allows: schema.Operations()},
	}}}
}

func setupV2(name string) schema.Version {
	return schema.Version{Name: "v2", VersionContent: schema.VersionContent{On: true, Tables: []schema.VersionTable{
		{Name: name, Table: "tags", Allows: schema.Operations()},
	}}}
}

func setupVersioned(posts string, versions ...schema.Version) *schema.Schema {
	return setupVersionedAt(2, posts, versions...)
}

func setupVersionedAt(last int, posts string, versions ...schema.Version) *schema.Schema {
	return &schema.Schema{Tables: map[string]*schema.Table{
		posts:   {Name: posts, API: true, Public: &schema.Public{}, Realtime: true},
		"notes": {Name: "notes", API: true, Public: &schema.Public{}, Realtime: true},
		"tags":  {Name: "tags", API: true, Public: &schema.Public{}, Realtime: true},
	}, Versions: versions, LastVersion: last}
}

func setupLive(s *schema.Schema) (func() *schema.Schema, func(*schema.Schema)) {
	var live atomic.Pointer[schema.Schema]
	live.Store(s)
	return live.Load, live.Store
}

func setupChangedMessage(table string) string {
	return fmt.Sprintf(`{"type":"changed","table":%q}`, table)
}

func Test_Hub_versionSubscribe(t *testing.T) {
	cases := []struct {
		name    string
		who     rules.Who
		message string
		want    string
	}{
		{name: "served name followed", who: admin, message: setupSubscribe("a"), want: `{"type":"subscribed"}`},
		{name: "visitor follows served name", message: setupSubscribe("a"), want: `{"type":"subscribed"}`},
		{name: "real name refused", who: admin, message: setupSubscribe("posts"),
			want: `{"type":"refused","code":"not_found","params":{"table":"posts"}}`},
		{name: "table not served refused", who: admin, message: setupSubscribe("tags"),
			want: `{"type":"refused","code":"not_found","params":{"table":"tags"}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupVersioned("posts", setupV1("posts", "title"), setupV2("c"))))
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who, Version: "v1"}))

			sendMessage(t, conn, c.message)
			expectMessage(t, conn, c.want)
		})
	}
}

func Test_Hub_versionSignals(t *testing.T) {
	renamed := setupVersioned("entries", setupV1("entries", "title"), setupV2("c"))
	changedV2 := setupVersioned("posts", setupV1("posts", "title"), setupV2("d"))
	cases := []struct {
		name string
		who  rules.Who
		act  func(hub *Hub, change func(*schema.Schema))
		want []string
	}{
		{name: "write signals a", who: admin,
			act:  func(hub *Hub, _ func(*schema.Schema)) { hub.Written(map[string]bool{"posts": true}) },
			want: []string{"a"}},
		{name: "visitor's write signals a",
			act:  func(hub *Hub, _ func(*schema.Schema)) { hub.Written(map[string]bool{"posts": true}) },
			want: []string{"a"}},
		{name: "write the visitor does not see signals nothing",
			act: func(hub *Hub, _ func(*schema.Schema)) { hub.Written(map[string]bool{"posts": false}) }},
		{name: "write of a table not served signals nothing", who: admin,
			act: func(hub *Hub, _ func(*schema.Schema)) { hub.Written(map[string]bool{"tags": true}) }},
		{name: "write of the real table renamed signals a", who: admin,
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(renamed)
				hub.Written(map[string]bool{"entries": true})
			},
			want: []string{"a"}},
		{name: "change of the real table signals a", who: admin,
			act:  func(hub *Hub, _ func(*schema.Schema)) { hub.Changed([]string{"posts"}) },
			want: []string{"a"}},
		{name: "change of a table not served signals nothing", who: admin,
			act: func(hub *Hub, _ func(*schema.Schema)) { hub.Changed([]string{"tags"}) }},
		{name: "change of v2 signals nothing", who: admin,
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(changedV2)
				hub.Changed(nil)
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupVersioned("posts", setupV1("posts", "title"), setupV2("c")))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who, Version: "v1"}))
			sendMessage(t, conn, setupSubscribe("a", "b"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			c.act(hub, change)
			hub.Written(map[string]bool{"notes": true})
			for _, table := range append(slices.Clone(c.want), "b") {
				expectMessage(t, conn, setupChangedMessage(table))
			}
		})
	}
}

func Test_Hub_versionChanged(t *testing.T) {
	cases := []struct {
		name string
		who  rules.Who
	}{
		{name: "admin", who: admin},
		{name: "visitor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupVersioned("posts", setupV1("posts", "title"), setupV2("c")))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who, Version: "v1"}))
			sendMessage(t, conn, setupSubscribe("a", "b"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			change(setupVersioned("posts", setupV1("posts", "label"), setupV2("c")))
			hub.Changed(nil)

			expectMessage(t, conn, setupChangedMessage("a"))
			expectMessage(t, conn, setupChangedMessage("b"))
		})
	}
}

func Test_Hub_versionWithoutVersion(t *testing.T) {
	off := setupV1("posts", "title")
	off.On = false
	cases := []struct {
		name string
		who  rules.Who
		act  func(hub *Hub, change func(*schema.Schema))
	}{
		{name: "a change of v1 leaves the API alone", who: admin,
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(setupVersioned("posts", setupV1("posts", "label"), setupV2("c")))
				hub.Changed(nil)
			}},
		{name: "a change of v1 leaves a visitor of the API alone",
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(setupVersioned("posts", setupV1("posts", "label"), setupV2("c")))
				hub.Changed(nil)
			}},
		{name: "a v1 switched off leaves the API alone", who: admin,
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(setupVersioned("posts", off, setupV2("c")))
				hub.Changed(nil)
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupVersioned("posts", setupV1("posts", "title"), setupV2("c")))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who}))
			sendMessage(t, conn, setupSubscribe("posts", "tags"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			c.act(hub, change)
			hub.Written(map[string]bool{"tags": true})

			expectMessage(t, conn, setupChangedMessage("tags"))
		})
	}
}

func Test_Hub_versionClosed(t *testing.T) {
	off := setupV1("posts", "title")
	off.On = false
	cases := []struct {
		name string
		who  rules.Who
		act  func(hub *Hub, change func(*schema.Schema))
	}{
		{name: "a v1 switched off closes", who: admin,
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(setupVersioned("posts", off, setupV2("c")))
				hub.Changed(nil)
			}},
		{name: "a v1 deleted closes a visitor",
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(setupVersioned("posts", setupV2("c")))
				hub.Changed(nil)
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupVersioned("posts", setupV1("posts", "title"), setupV2("c")))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: c.who, Version: "v1"}))
			sendMessage(t, conn, setupSubscribe("a"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			c.act(hub, change)

			closed := expectClose(t, conn)
			assert.Equal(t, websocket.StatusGoingAway, closed.Code)
			assert.Equal(t, "version", closed.Reason)
		})
	}
}

func Test_Hub_versionCurrent(t *testing.T) {
	current, change := setupLive(setupVersionedAt(0, "posts"))
	hub := setupHub(t, current)
	conn := setupDial(t, setupServer(t, hub, Session{Who: admin, Version: "v1"}))
	sendMessage(t, conn, setupSubscribe("posts"))
	expectMessage(t, conn, `{"type":"subscribed"}`)

	hub.Written(map[string]bool{"posts": true})
	expectMessage(t, conn, setupChangedMessage("posts"))

	change(setupVersionedAt(1, "posts", setupV1("posts", "title")))
	hub.Changed(nil)

	sendMessage(t, conn, setupSubscribe("a"))
	expectMessage(t, conn, `{"type":"subscribed"}`)
	hub.Written(map[string]bool{"posts": true})
	expectMessage(t, conn, setupChangedMessage("a"))

	change(setupVersionedAt(1, "entries", setupV1("entries", "title")))
	hub.Written(map[string]bool{"entries": true})
	expectMessage(t, conn, setupChangedMessage("a"))
}

func Test_Hub_versionDeprecated(t *testing.T) {
	current, change := setupLive(setupVersioned("posts", setupV1("posts", "title"), setupV2("c")))
	hub := setupHub(t, current)
	conn := setupDial(t, setupServer(t, hub, Session{Who: admin, Version: "v1"}))
	sendMessage(t, conn, setupSubscribe("a", "b"))
	expectMessage(t, conn, `{"type":"subscribed"}`)

	deprecated := setupV1("posts", "title")
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	deprecated.DeprecatedAt = &at
	change(setupVersioned("posts", deprecated, setupV2("c")))
	hub.Changed(nil)
	hub.Written(map[string]bool{"notes": true})

	expectMessage(t, conn, setupChangedMessage("b"))
}

func setupShopContent(tags []string) schema.VersionContent {
	return schema.VersionContent{On: true, Tables: []schema.VersionTable{
		{Name: "a", Table: "posts", Allows: schema.Operations()},
		{Name: "b", Table: "notes", Allows: []string{schema.OpCreate, schema.OpUpdate, schema.OpDelete}},
		{Name: "c", Table: "tags", Allows: tags},
	}}
}

func setupApp(content schema.VersionContent, versions ...schema.Version) *schema.Schema {
	s := setupVersioned("posts", versions...)
	s.APIs = map[string][]schema.Version{"shop": {{Name: "v1", VersionContent: content}}}
	return s
}

func Test_Hub_apiSubscribe(t *testing.T) {
	cases := []struct {
		name    string
		message string
		want    string
	}{
		{name: "served name followed", message: setupSubscribe("a"), want: `{"type":"subscribed"}`},
		{name: "table without read refused", message: setupSubscribe("b"),
			want: `{"type":"refused","code":"not_found","params":{"table":"b"}}`},
		{name: "real name refused", message: setupSubscribe("posts"),
			want: `{"type":"refused","code":"not_found","params":{"table":"posts"}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hub := setupHub(t, fixed(setupApp(setupShopContent(schema.Operations()))))
			conn := setupDial(t, setupServer(t, hub, Session{Who: admin, API: "shop"}))

			sendMessage(t, conn, c.message)
			expectMessage(t, conn, c.want)
		})
	}
}

func Test_Hub_apiSignals(t *testing.T) {
	cases := []struct {
		name string
		act  func(hub *Hub, change func(*schema.Schema))
		want []string
	}{
		{name: "write signals the name of the current version",
			act:  func(hub *Hub, _ func(*schema.Schema)) { hub.Written(map[string]bool{"posts": true}) },
			want: []string{"a"}},
		{name: "write of a table without read signals nothing",
			act: func(hub *Hub, _ func(*schema.Schema)) { hub.Written(map[string]bool{"notes": true}) }},
		{name: "change of the main versions leaves the API alone",
			act: func(hub *Hub, change func(*schema.Schema)) {
				change(setupApp(setupShopContent(schema.Operations()), setupV1("posts", "label"), setupV2("c")))
				hub.Changed(nil)
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			current, change := setupLive(setupApp(setupShopContent(schema.Operations()),
				setupV1("posts", "title"), setupV2("c")))
			hub := setupHub(t, current)
			conn := setupDial(t, setupServer(t, hub, Session{Who: admin, API: "shop"}))
			sendMessage(t, conn, setupSubscribe("a", "c"))
			expectMessage(t, conn, `{"type":"subscribed"}`)

			c.act(hub, change)
			hub.Written(map[string]bool{"tags": true})
			for _, table := range append(slices.Clone(c.want), "c") {
				expectMessage(t, conn, setupChangedMessage(table))
			}
		})
	}
}

func Test_Hub_apiChanged(t *testing.T) {
	current, change := setupLive(setupApp(setupShopContent(schema.Operations())))
	hub := setupHub(t, current)
	conn := setupDial(t, setupServer(t, hub, Session{Who: admin, API: "shop"}))
	sendMessage(t, conn, setupSubscribe("a", "c"))
	expectMessage(t, conn, `{"type":"subscribed"}`)

	change(setupApp(setupShopContent([]string{schema.OpRead})))
	hub.Changed(nil)

	expectMessage(t, conn, setupChangedMessage("a"))
	expectMessage(t, conn, setupChangedMessage("c"))
}

func Test_Hub_apiDeleted(t *testing.T) {
	current, change := setupLive(setupApp(setupShopContent(schema.Operations())))
	hub := setupHub(t, current)
	conn := setupDial(t, setupServer(t, hub, Session{Who: admin, API: "shop"}))
	sendMessage(t, conn, setupSubscribe("a"))
	expectMessage(t, conn, `{"type":"subscribed"}`)

	change(setupVersioned("posts"))
	hub.Changed(nil)

	closed := expectClose(t, conn)
	assert.Equal(t, websocket.StatusGoingAway, closed.Code)
	assert.Equal(t, "version", closed.Reason)
}
