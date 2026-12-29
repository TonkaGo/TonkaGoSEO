// Package tonkagoseo is the SEO bundle of TonkaGo: an audit of the SEO
// texts of all pages and the analytics / verification snippets for the
// public <head>.
//
// Register it in the project binary with
//
//	tonkago.WithBundle(tonkagoseo.Bundle())
package tonkagoseo

import (
	"context"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"sync"
	"time"

	"github.com/TonkaGo/TonkaGoCore"
	"github.com/TonkaGo/TonkaGoCore/bundle"
	"github.com/TonkaGo/TonkaGoSEO/migrations"
)

// BundleManifest is the public description of the bundle.
var BundleManifest = tonkago.BundleManifest{
	Key:               "seo",
	Name:              "TonkaGoSEO",
	Version:           "1.0.0-rc.2",
	MinCore:           "1.0.0-rc.9",
	MinStudio:         "1.0.0-rc.2",
	Description:       "SEO audit and analytics snippets for TonkaGo",
	Permissions:       []string{"seo.manage"},
	PermissionCatalog: []tonkago.BundlePermission{{Key: "seo.manage", Label: "Manage SEO"}},
	Navigation: []tonkago.BundleNavigationItem{
		// Group "seo": the entries join the studio's SEO group (next to
		// robots.txt) instead of the Extensions group.
		{Key: "seo-audit", Label: "SEO audit", Icon: "fact_check", Route: "/admin/plugins/seo", Sidebar: true, Group: "seo"},
		{Key: "seo-analytics", Label: "Analytics", Icon: "monitoring", Route: "/admin/plugins/seo/analytics", Group: "seo"},
	},
	Routes: []tonkago.BundleRoute{
		{Method: "GET", Path: "/admin/plugins/seo"},
		{Method: "GET", Path: "/admin/plugins/seo/analytics"},
		{Method: "GET", Path: "/admin/plugins/seo/analytics/api"},
		{Method: "PUT", Path: "/admin/plugins/seo/analytics/api"},
		{Method: "DELETE", Path: "/admin/plugins/seo/analytics/api"},
	},
}

var (
	_ tonkago.Bundle           = (*seoBundle)(nil)
	_ tonkago.HeadProvider     = (*seoBundle)(nil)
	_ bundle.HostAware         = (*seoBundle)(nil)
	_ bundle.MigrationProvider = (*seoBundle)(nil)
)

// settingsCacheTTL is how long the head snippet settings stay in memory.
const settingsCacheTTL = 60 * time.Second

var errNoHost = errors.New("core host unavailable")

type seoBundle struct {
	mu    sync.Mutex
	host  bundle.Host
	store settingsStore
	cache *cachedSettings
}

// Bundle returns the bundle for registration with tonkago.WithBundle.
func Bundle() tonkago.Bundle {
	return &seoBundle{cache: newCachedSettings(settingsCacheTTL)}
}

func (b *seoBundle) Manifest() tonkago.BundleManifest { return BundleManifest }

func (b *seoBundle) AdminHandler() http.Handler { return http.HandlerFunc(b.serveAdmin) }

// Migrations exposes the bundle migrations (version table goose_bundle_seo).
func (b *seoBundle) Migrations() fs.FS { return migrations.FS }

// BindHost receives the core host.
func (b *seoBundle) BindHost(h bundle.Host) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.host = h
}

// settingsStore lazily builds the store on the bundle's own tables.
func (b *seoBundle) settingsStore() (settingsStore, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.store != nil {
		return b.store, nil
	}
	if b.host == nil {
		return nil, errNoHost
	}
	db := b.host.DB()
	if db == nil {
		return nil, errors.New("seo bundle: database not available")
	}
	b.store = pgSettingsStore{db: db}
	return b.store, nil
}

// HeadHTML adds the analytics and verification snippets to the <head>
// of public pages. It never fails the page: without settings, or on a
// database error, it adds nothing.
func (b *seoBundle) HeadHTML(ctx context.Context, page tonkago.HeadPage) template.HTML {
	store, err := b.settingsStore()
	if err != nil {
		return ""
	}
	scope := page.SiteKey
	if !validScope(scope) {
		scope = ""
	}
	s, _ := resolve(b.cache.get(ctx, store), scope)
	return s.Snippet()
}
