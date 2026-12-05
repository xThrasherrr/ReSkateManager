package plugins

import (
	"encoding/json"
	"fmt"
)

// What a plugin publishes: values it lets out of the panel, as public does a
// board, for a website to read at GET /api/public/{plugin}/{name}. They're
// kept with the plugin's runner, so a fresh start keeps them and they go once
// it stops.

const maxPublished = 16 // names a plugin publishes at once

// publish answers publish(name, value): value kept as JSON, nil taking it back.
func (r *runner) publish(v, value any) error {
	name, ok := v.(string)
	if !ok || !boardRe.MatchString(name) {
		return fmt.Errorf("bad argument #1 to 'publish' (a name: up to 64 of a-z, 0-9 and _.:-)")
	}
	var b []byte
	if value != nil {
		j, err := jsonValue(value, 0)
		if err != nil {
			return fmt.Errorf("bad argument #2 to 'publish' (%v)", err)
		}
		if b, err = json.Marshal(j); err != nil {
			return fmt.Errorf("bad argument #2 to 'publish' (%v)", err)
		}
		if len(b) > maxValue {
			return fmt.Errorf("bad argument #2 to 'publish' (%d KB of JSON at most)", maxValue>>10)
		}
	}
	r.pubMu.Lock()
	defer r.pubMu.Unlock()
	if b == nil {
		delete(r.published, name)
		return nil
	}
	if _, had := r.published[name]; !had && len(r.published) >= maxPublished {
		return fmt.Errorf("a plugin publishes %d names at most", maxPublished)
	}
	if r.published == nil {
		r.published = map[string][]byte{}
	}
	r.published[name] = b
	return nil
}

// Published is what the running plugin id last published as name, as JSON.
func (m *Manager) Published(id, name string) ([]byte, bool) {
	cur := m.running.Load()
	if cur == nil {
		return nil, false
	}
	for _, r := range *cur {
		if r.p.ID == id {
			r.pubMu.Lock()
			defer r.pubMu.Unlock()
			b, ok := r.published[name]
			return b, ok
		}
	}
	return nil, false
}
