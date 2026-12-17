package tonkagoseo

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/tonkago/tonkago/bundle"
)

const analyticsKey = "analytics"

// settingsStore persists the analytics settings.
type settingsStore interface {
	Load(ctx context.Context) (Settings, error)
	Save(ctx context.Context, s Settings) error
}

// pgSettingsStore keeps the settings in the bundle's own table
// seo_settings, through the database handle the host hands out.
type pgSettingsStore struct{ db bundle.DB }

func (p pgSettingsStore) Load(ctx context.Context) (Settings, error) {
	var raw []byte
	err := p.db.QueryRow(ctx, `SELECT value FROM seo_settings WHERE key = $1`, analyticsKey).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(raw, &s); err != nil {
		return Settings{}, err
	}
	s.Normalize()
	return s, nil
}

func (p pgSettingsStore) Save(ctx context.Context, s Settings) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	_, err = p.db.Exec(ctx, `INSERT INTO seo_settings (key, value, updated_at) VALUES ($1, $2, now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, analyticsKey, raw)
	return err
}

// cachedSettings keeps the settings in memory for a short time: the
// head snippet is rendered on every public page and must stay cheap.
type cachedSettings struct {
	mu     sync.Mutex
	loaded time.Time
	value  Settings
	ttl    time.Duration
	now    func() time.Time
}

func newCachedSettings(ttl time.Duration) *cachedSettings {
	return &cachedSettings{ttl: ttl, now: time.Now}
}

func (c *cachedSettings) get(ctx context.Context, store settingsStore) Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loaded.IsZero() && c.now().Sub(c.loaded) < c.ttl {
		return c.value
	}
	s, err := store.Load(ctx)
	if err != nil {
		// A database error must not break public pages: keep the last
		// known value and retry after the TTL.
		c.loaded = c.now()
		return c.value
	}
	c.value, c.loaded = s, c.now()
	return s
}

func (c *cachedSettings) set(s Settings) {
	c.mu.Lock()
	c.value, c.loaded = s, c.now()
	c.mu.Unlock()
}
