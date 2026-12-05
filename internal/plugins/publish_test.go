package plugins

import (
	"context"
	"testing"
)

// A plugin publishes values as JSON, takes one back with nil, is refused a bad
// name, a value JSON can't hold or one name too many, and its values go once
// it stops.
func TestPublish(t *testing.T) {
	m := newManager(t)
	addPlugin(t, m, "site", "", `
publish("teams.week", {rows = {{rank = 1, name = "Night Shift", value = 14}}})
publish("gone", 1)
publish("gone", nil)
log("name", pcall(publish, "Bad Name", 1))
log("value", pcall(publish, "x", print))
log("big", pcall(publish, "x", string.rep("a", 70000)))
for i = 1, 15 do publish("n" .. i, i) end
log("many", pcall(publish, "n16", 16))
log("again", pcall(publish, "n1", 1))
log("up")
`)
	enable(t, m, "site")
	waitFor(t, func() bool { return hasLine(m, "site", "up") })
	for _, w := range []string{
		"name false", "bad argument #1 to 'publish' (a name",
		"value false", "bad argument #2 to 'publish' (can't send a function)",
		"big false", "64 KB of JSON at most",
		"many false", "a plugin publishes 16 names at most",
		"again true",
	} {
		if !hasLine(m, "site", w) {
			t.Errorf("no %q in %q", w, lines(m, "site"))
		}
	}
	if b, ok := m.Published("site", "teams.week"); !ok || string(b) != `{"rows":[{"name":"Night Shift","rank":1,"value":14}]}` {
		t.Errorf("teams.week: %s %v", b, ok)
	}
	for _, c := range [][2]string{{"site", "gone"}, {"site", "x"}, {"nope", "teams.week"}} {
		if b, ok := m.Published(c[0], c[1]); ok {
			t.Errorf("%s %s: %s", c[0], c[1], b)
		}
	}
	if err := m.SetEnabled(context.Background(), "site", false); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.Published("site", "teams.week"); ok {
		t.Error("still published once it stopped")
	}
}
