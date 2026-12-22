package tonkagoseo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/TonkaGo/TonkaGoCore"
	"github.com/TonkaGo/TonkaGoCore/bundle"
	"github.com/TonkaGo/TonkaGoCore/bundle/bundletest"
)

func doc(path, lang, title, desc string) bundle.Document {
	return bundle.Document{Path: path, Language: lang, SeoTitle: title, SeoDescription: desc}
}

func TestAuditMissingAndLength(t *testing.T) {
	good := "Ein guter Titel mit passender Länge hier"
	desc := strings.Repeat("Beschreibung ", 7) // 91 characters
	rows := Audit([]bundle.Document{
		doc("/a", "de", good, desc),
		doc("/b", "de", "", ""),
		doc("/c", "de", "kurz", strings.Repeat("x", 200)),
	})
	if rows[0].Level != LevelOK {
		t.Fatalf("good page: want OK, got %v %v", rows[0].Level, rows[0].Issues)
	}
	if rows[1].Level != LevelBad || len(rows[1].Issues) != 2 {
		t.Fatalf("empty page: want Bad with 2 issues, got %v %v", rows[1].Level, rows[1].Issues)
	}
	if rows[2].Level != LevelWarn {
		t.Fatalf("short title / long description: want Warn, got %v", rows[2].Level)
	}
	s := Summarize(rows)
	if s.Total != 3 || s.OK != 1 || s.Warn != 1 || s.Bad != 1 {
		t.Fatalf("summary: %+v", s)
	}
}

func TestAuditDuplicatesPerLanguage(t *testing.T) {
	title := "Gleicher Titel auf mehreren Seiten ok"
	desc := strings.Repeat("Beschreibung ", 7)
	rows := Audit([]bundle.Document{
		doc("/a", "de", title, desc),
		doc("/b", "de", "  "+strings.ToUpper(title), desc),
		doc("/c", "en", title, desc),
	})
	if rows[0].Level != LevelWarn || rows[1].Level != LevelWarn {
		t.Fatalf("duplicates in one language must warn: %v %v", rows[0].Level, rows[1].Level)
	}
	if rows[2].Level != LevelOK {
		t.Fatalf("same text in another language is not a duplicate: %v %v", rows[2].Level, rows[2].Issues)
	}
}

func TestSettingsValidate(t *testing.T) {
	valid := Settings{
		PlausibleDomain: "example.ch", GA4ID: "G-ABC123XYZ",
		MatomoURL: "https://stats.example.ch/", MatomoSiteID: "3",
		CloudflareToken:    strings.Repeat("a1", 16),
		GoogleVerification: strings.Repeat("A", 30),
	}
	if errs := valid.Validate(); len(errs) != 0 {
		t.Fatalf("valid settings rejected: %v", errs)
	}
	if errs := (Settings{}).Validate(); len(errs) != 0 {
		t.Fatalf("empty settings must be valid: %v", errs)
	}
	bad := []Settings{
		{PlausibleDomain: `x.ch"><script>`},
		{GA4ID: "UA-1"},
		{MatomoURL: "http://insecure.example.ch/", MatomoSiteID: "1"},
		{MatomoURL: "https://stats.example.ch/'+alert(1)+'", MatomoSiteID: "1"},
		{MatomoURL: "https://stats.example.ch/", MatomoSiteID: "1;x"},
		{MatomoSiteID: "1"},
		{CloudflareToken: "nothex"},
		{GoogleVerification: `abc"><script>alert(1)</script>`},
	}
	for i, s := range bad {
		if len(s.Validate()) == 0 {
			t.Errorf("bad[%d] %+v must be rejected", i, s)
		}
	}
}

func TestSnippetBuildsOnlyFromValidValues(t *testing.T) {
	s := Settings{PlausibleDomain: "example.ch", GA4ID: "G-ABC123XYZ"}
	out := string(s.Snippet())
	for _, want := range []string{`data-domain="example.ch"`, `gtag/js?id=G-ABC123XYZ`, `gtag('config','G-ABC123XYZ')`} {
		if !strings.Contains(out, want) {
			t.Errorf("snippet lacks %q:\n%s", want, out)
		}
	}
	if got := (Settings{}).Snippet(); got != "" {
		t.Errorf("empty settings must give an empty snippet, got %q", got)
	}
}

func TestSnippetSkipsInjectedValues(t *testing.T) {
	// A corrupt stored value must never reach the page.
	s := Settings{
		PlausibleDomain:    `x.ch"><script>alert(1)</script>`,
		GA4ID:              `G-ABC');alert(1);//`,
		MatomoURL:          `https://stats.example.ch/');alert(1);//`,
		MatomoSiteID:       "1",
		CloudflareToken:    `"}'><script>`,
		GoogleVerification: `"><script>alert(1)</script>`,
	}
	if out := string(s.Snippet()); out != "" {
		t.Fatalf("injected values must produce no markup, got:\n%s", out)
	}
}

type fakeStore struct {
	rows    map[string]Settings
	err     error
	loads   int
	deleted []string
}

func newFakeStore() *fakeStore { return &fakeStore{rows: map[string]Settings{}} }

func (f *fakeStore) LoadAll(context.Context) (map[string]Settings, error) {
	f.loads++
	if f.err != nil {
		return nil, f.err
	}
	out := make(map[string]Settings, len(f.rows))
	for k, v := range f.rows {
		out[k] = v
	}
	return out, nil
}

func (f *fakeStore) Save(_ context.Context, scope string, s Settings) error {
	f.rows[scope] = s
	return f.err
}

func (f *fakeStore) Delete(_ context.Context, scope string) error {
	delete(f.rows, scope)
	f.deleted = append(f.deleted, scope)
	return f.err
}

func TestScopeValidation(t *testing.T) {
	for _, ok := range []string{"", "main", "shop-ch", "site_2", "a.b"} {
		if !validScope(ok) {
			t.Errorf("scope %q must be valid", ok)
		}
	}
	for _, bad := range []string{"-x", "a b", "a:b", "a/b", "../x", `x"y`, strings.Repeat("a", 65)} {
		if validScope(bad) {
			t.Errorf("scope %q must be rejected", bad)
		}
	}
	if k := rowKey(""); k != "analytics" {
		t.Errorf("global row key = %q", k)
	}
	if s, ok := scopeOf(rowKey("shop")); !ok || s != "shop" {
		t.Errorf("scopeOf round trip = %q %v", s, ok)
	}
	if _, ok := scopeOf("other"); ok {
		t.Error("foreign keys must be ignored")
	}
}

func TestResolveSiteOverridesDefault(t *testing.T) {
	all := map[string]Settings{
		"":     {PlausibleDomain: "example.ch"},
		"shop": {GA4ID: "G-SHOP1234"},
	}
	if s, own := resolve(all, "shop"); !own || s.GA4ID != "G-SHOP1234" || s.PlausibleDomain != "" {
		t.Fatalf("a site with own settings replaces the default: %+v own=%v", s, own)
	}
	if s, own := resolve(all, "blog"); own || s.PlausibleDomain != "example.ch" {
		t.Fatalf("a site without own settings inherits the default: %+v own=%v", s, own)
	}
	if s, own := resolve(all, ""); !own || s.PlausibleDomain != "example.ch" {
		t.Fatalf("default scope: %+v own=%v", s, own)
	}
}

func TestCacheLoadsOncePerTTLAndSurvivesErrors(t *testing.T) {
	now := time.Unix(1_000, 0)
	c := newCachedSettings(time.Minute)
	c.now = func() time.Time { return now }
	store := newFakeStore()
	store.rows[""] = Settings{PlausibleDomain: "example.ch"}

	if got := c.get(context.Background(), store); got[""].PlausibleDomain != "example.ch" {
		t.Fatalf("first load: %+v", got)
	}
	c.get(context.Background(), store)
	if store.loads != 1 {
		t.Fatalf("want 1 load within the TTL, got %d", store.loads)
	}

	c.invalidate()
	c.get(context.Background(), store)
	if store.loads != 2 {
		t.Fatalf("invalidate must force a reload, loads=%d", store.loads)
	}

	now = now.Add(2 * time.Minute)
	store.err = errors.New("db down")
	if got := c.get(context.Background(), store); got[""].PlausibleDomain != "example.ch" {
		t.Fatalf("a database error must keep the last value, got %+v", got)
	}
}

func TestHeadHTMLWithoutHostAddsNothing(t *testing.T) {
	b := Bundle().(tonkago.HeadProvider)
	if got := b.HeadHTML(context.Background(), tonkago.HeadPage{}); got != "" {
		t.Fatalf("no host: want empty head, got %q", got)
	}
}

func TestHeadHTMLPerSite(t *testing.T) {
	store := newFakeStore()
	store.rows[""] = Settings{PlausibleDomain: "example.ch"}
	store.rows["shop"] = Settings{PlausibleDomain: "shop.example.ch"}
	b := &seoBundle{cache: newCachedSettings(time.Minute), store: store}
	head := func(site string) string {
		return string(b.HeadHTML(context.Background(), tonkago.HeadPage{SiteKey: site}))
	}

	if got := head("shop"); !strings.Contains(got, `data-domain="shop.example.ch"`) || strings.Contains(got, `"example.ch"`) {
		t.Fatalf("shop must use its own settings: %s", got)
	}
	if got := head("blog"); !strings.Contains(got, `data-domain="example.ch"`) {
		t.Fatalf("blog must inherit the default: %s", got)
	}
	if got := head(""); !strings.Contains(got, `data-domain="example.ch"`) {
		t.Fatalf("no site key must use the default: %s", got)
	}
	if got := head(`x"><script>`); !strings.Contains(got, `data-domain="example.ch"`) || strings.Contains(got, "<script>x") {
		t.Fatalf("an invalid site key must fall back to the default: %s", got)
	}
}

func TestAdminRoutesAndMethods(t *testing.T) {
	b := &seoBundle{cache: newCachedSettings(time.Minute), store: newFakeStore()}
	h := b.AdminHandler()

	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/admin/plugins/seo/analytics", http.StatusOK},
		{http.MethodPost, "/admin/plugins/seo/analytics", http.StatusMethodNotAllowed},
		{http.MethodGet, "/admin/plugins/seo", http.StatusOK}, // no host: renders the error notice
		{http.MethodGet, "/admin/plugins/seo/", http.StatusOK},
		{http.MethodGet, "/admin/plugins/seo/static/seo.css", http.StatusOK},
		{http.MethodGet, "/admin/plugins/seo/static/../analytics.go", http.StatusNotFound},
		{http.MethodGet, "/admin/plugins/seo/static/unknown.js", http.StatusNotFound},
		{http.MethodGet, "/admin/plugins/seo/nope", http.StatusNotFound},
		{http.MethodPost, "/admin/plugins/seo/analytics/api", http.StatusMethodNotAllowed},
		{http.MethodDelete, "/admin/plugins/seo/analytics/api", http.StatusBadRequest}, // the default can not be deleted
		{http.MethodGet, "/admin/plugins/seo/analytics/api?site=a%20b", http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != c.want {
			t.Errorf("%s %s: want %d, got %d", c.method, c.path, c.want, rec.Code)
		}
	}
}

func TestAuditPageEscapesDocumentTexts(t *testing.T) {
	rows := Audit([]bundle.Document{doc("/x", "de", `<script>alert(1)</script>`, `"><img src=x onerror=alert(1)>`)})
	rec := httptest.NewRecorder()
	renderPage(rec, httptest.NewRequest("GET", "/", nil), "audit.html", pageData{Title: "SEO-Audit", Icon: "travel_explore", Active: "audit", Rows: rows, Summary: Summarize(rows)})
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if strings.Contains(body, "<script>alert(1)</script>") || strings.Contains(body, `"><img`) {
		t.Fatalf("document texts must be escaped:\n%s", body)
	}
	if !strings.Contains(body, "studio-pill is-danger") && !strings.Contains(body, "studio-pill is-warning") {
		t.Fatalf("status pill missing:\n%s", body)
	}
}

type accessHost struct {
	bundle.Host
	access bundle.Access
}

func (h accessHost) AccessFromRequest(*http.Request) (bundle.Access, error) { return h.access, nil }

// Matomo loads its script from the stored address: only administrators
// may name a new one.
func TestNewMatomoAddressNeedsAdmin(t *testing.T) {
	store := newFakeStore()
	save := func(access bundle.Access, query, address string) (int, string) {
		b := &seoBundle{cache: newCachedSettings(time.Minute), store: store, host: accessHost{access: access}}
		rec := httptest.NewRecorder()
		b.AdminHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/admin/plugins/seo/analytics/api"+query,
			strings.NewReader(`{"matomo_url":"`+address+`","matomo_site_id":"1"}`)))
		return rec.Code, rec.Body.String()
	}
	editor, admin := bundletest.UserAccess(t, 5, false, "seo.manage"), bundletest.UserAccess(t, 1, true)
	if code, body := save(editor, "", "https://evil.example/x/"); code != http.StatusForbidden || !strings.Contains(body, "matomo_url") || len(store.rows) != 0 {
		t.Fatalf("editor: %d %s %+v", code, body, store.rows)
	}
	if code, body := save(admin, "", "https://stats.example.ch/"); code != http.StatusOK {
		t.Fatalf("admin: %d %s", code, body)
	}
	if code, body := save(editor, "?site=shop", "https://stats.example.ch"); code != http.StatusOK {
		t.Fatalf("editor with a known address: %d %s", code, body)
	}
	if code, _ := save(editor, "?site=shop", "https://stats.example.ch.evil.example/"); code != http.StatusForbidden {
		t.Fatalf("editor with a similar address: %d", code)
	}
}

func TestAPIPerSiteSaveInheritAndReset(t *testing.T) {
	store := newFakeStore()
	b := &seoBundle{cache: newCachedSettings(time.Minute), store: store}
	h := b.AdminHandler()
	const api = "/admin/plugins/seo/analytics/api"
	do := func(method, query, body string) (int, scopeResponse) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, api+query, strings.NewReader(body)))
		var out scopeResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	if code, _ := do(http.MethodPut, "", `{"ga4_id":"nope"}`); code != http.StatusBadRequest {
		t.Fatalf("invalid value: want 400, got %d", code)
	}
	if len(store.rows) != 0 {
		t.Fatalf("invalid value must not be stored: %+v", store.rows)
	}
	if code, _ := do(http.MethodPut, "", `{"unknown_field":"x"}`); code != http.StatusBadRequest {
		t.Fatalf("unknown field: want 400, got %d", code)
	}

	if code, got := do(http.MethodPut, "", `{"plausible_domain":" Example.CH "}`); code != http.StatusOK || got.Settings.PlausibleDomain != "example.ch" || !got.Own {
		t.Fatalf("default save: %d %+v", code, got)
	}
	if store.rows[""].PlausibleDomain != "example.ch" {
		t.Fatalf("value must be normalized, got %+v", store.rows)
	}

	// A site without own settings shows the default.
	if code, got := do(http.MethodGet, "?site=shop", ""); code != http.StatusOK || got.Own || got.Settings.PlausibleDomain != "example.ch" {
		t.Fatalf("inherit: %d %+v", code, got)
	}
	// Saving for the site creates its own settings and leaves the default alone.
	if code, got := do(http.MethodPut, "?site=shop", `{"ga4_id":"g-shop1234"}`); code != http.StatusOK || !got.Own || got.Settings.GA4ID != "G-SHOP1234" {
		t.Fatalf("site save: %d %+v", code, got)
	}
	if store.rows[""].GA4ID != "" || store.rows["shop"].PlausibleDomain != "" {
		t.Fatalf("scopes must stay independent: %+v", store.rows)
	}
	// Reset removes the own settings; the site inherits again.
	if code, got := do(http.MethodDelete, "?site=shop", ""); code != http.StatusOK || got.Own || got.Settings.PlausibleDomain != "example.ch" {
		t.Fatalf("reset: %d %+v", code, got)
	}
	if _, ok := store.rows["shop"]; ok {
		t.Fatalf("own settings must be deleted: %+v", store.rows)
	}
}
