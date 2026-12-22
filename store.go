package tonkagoseo

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/TonkaGo/TonkaGoCore/bundle"
)

const (
	globalKey  = "analytics"
	sitePrefix = "analytics:"
)

// A scope is "" (the default for all sites) or the key of one site. A
// site with its own settings uses them instead of the default; a site
// without them inherits the default.
var reScope = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func validScope(scope string) bool { return scope == "" || reScope.MatchString(scope) }

func rowKey(scope string) string {
	if scope == "" {
		return globalKey
	}
	return sitePrefix + scope
}

func scopeOf(key string) (string, bool) {
	if key == globalKey {
		return "", true
	}
	if strings.HasPrefix(key, sitePrefix) {
		scope := strings.TrimPrefix(key, sitePrefix)
		return scope, validScope(scope) && scope != ""
	}
	return "", false
}

// settingsStore persists the analytics settings of all scopes.
type settingsStore interface {
	LoadAll(ctx context.Context) (map[string]Settings, error)
	Save(ctx context.Context, scope string, s Settings) error
	Delete(ctx context.Context, scope string) error
}

// pgSettingsStore keeps the settings in the bundle's own table
// seo_settings, through the database handle the host hands out.
type pgSettingsStore struct{ db bundle.DB }

func (p pgSettingsStore) LoadAll(ctx context.Context) (map[string]Settings, error) {
	rows, err := p.db.Query(ctx, `SELECT key, value FROM seo_settings WHERE key = $1 OR key LIKE $2`, globalKey, sitePrefix+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := map[string]Settings{}
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		scope, ok := scopeOf(key)
		if !ok {
			continue
		}
		var s Settings
		if err := json.Unmarshal(raw, &s); err != nil {
			continue // a corrupt row must not break the others
		}
		s.Normalize()
		all[scope] = s
	}
	return all, rows.Err()
}

func (p pgSettingsStore) Save(ctx context.Context, scope string, s Settings) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = p.db.Exec(ctx, `INSERT INTO seo_settings (key, value, updated_at) VALUES ($1, $2, now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, rowKey(scope), raw)
	return err
}

func (p pgSettingsStore) Delete(ctx context.Context, scope string) error {
	_, err := p.db.Exec(ctx, `DELETE FROM seo_settings WHERE key = $1`, rowKey(scope))
	return err
}

// resolve returns the settings that apply to a site: its own, else the
// default. own tells which one it was.
func resolve(all map[string]Settings, scope string) (s Settings, own bool) {
	if scope != "" {
		if s, ok := all[scope]; ok {
			return s, true
		}
	}
	return all[""], scope == ""
}

// cachedSettings keeps all scopes in memory for a short time: the head
// snippet is rendered on every public page and must stay cheap.
type cachedSettings struct {
	mu     sync.Mutex
	loaded time.Time
	value  map[string]Settings
	ttl    time.Duration
	now    func() time.Time
}

func newCachedSettings(ttl time.Duration) *cachedSettings {
	return &cachedSettings{ttl: ttl, now: time.Now}
}

func (c *cachedSettings) get(ctx context.Context, store settingsStore) map[string]Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loaded.IsZero() && c.now().Sub(c.loaded) < c.ttl {
		return c.value
	}
	all, err := store.LoadAll(ctx)
	if err != nil {
		// A database error must not break public pages: keep the last
		// known value and retry after the TTL.
		c.loaded = c.now()
		return c.value
	}
	c.value, c.loaded = all, c.now()
	return all
}

// invalidate makes the next get reload from the store.
func (c *cachedSettings) invalidate() {
	c.mu.Lock()
	c.loaded = time.Time{}
	c.mu.Unlock()
}
