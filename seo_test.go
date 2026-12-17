package tonkagoseo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonkago/tonkago"
	"github.com/tonkago/tonkago/bundle"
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
	settings Settings
	err      error
	loads    int
}

func (f *fakeStore) Load(context.Context) (Settings, error) {
	f.loads++
	return f.settings, f.err
}
func (f *fakeStore) Save(_ context.Context, s Settings) error { f.settings = s; return f.err }

func TestCacheLoadsOncePerTTLAndSurvivesErrors(t *testing.T) {
	now := time.Unix(1_000, 0)
	c := newCachedSettings(time.Minute)
	c.now = func() time.Time { return now }
	store := &fakeStore{settings: Settings{PlausibleDomain: "example.ch"}}

	if got := c.get(context.Background(), store); got.PlausibleDomain != "example.ch" {
		t.Fatalf("first load: %+v", got)
	}
	c.get(context.Background(), store)
	if store.loads != 1 {
		t.Fatalf("want 1 load within the TTL, got %d", store.loads)
	}

	now = now.Add(2 * time.Minute)
	store.err = errors.New("db down")
	if got := c.get(context.Background(), store); got.PlausibleDomain != "example.ch" {
		t.Fatalf("a database error must keep the last value, got %+v", got)
	}
}

func TestHeadHTMLWithoutHostAddsNothing(t *testing.T) {
	b := Bundle().(tonkago.HeadProvider)
	if got := b.HeadHTML(context.Background(), tonkago.HeadPage{}); got != "" {
		t.Fatalf("no host: want empty head, got %q", got)
	}
}

func TestAdminRoutesAndMethods(t *testing.T) {
	b := &seoBundle{cache: newCachedSettings(time.Minute), store: &fakeStore{}}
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
		{http.MethodDelete, "/admin/plugins/seo/analytics/api", http.StatusMethodNotAllowed},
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
	renderPage(rec, "audit.html", pageData{Title: "SEO-Audit", Icon: "travel_explore", Active: "audit", Rows: rows, Summary: Summarize(rows)})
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

func TestAPIRejectsInvalidAndSavesValid(t *testing.T) {
	store := &fakeStore{}
	b := &seoBundle{cache: newCachedSettings(time.Minute), store: store}
	h := b.AdminHandler()
	put := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/admin/plugins/seo/analytics/api", strings.NewReader(body)))
		return rec
	}

	if rec := put(`{"ga4_id":"nope"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid value: want 400, got %d", rec.Code)
	}
	if store.settings != (Settings{}) {
		t.Fatalf("invalid value must not be stored: %+v", store.settings)
	}
	if rec := put(`{"unknown_field":"x"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field: want 400, got %d", rec.Code)
	}
	if rec := put(`{"ga4_id":" g-abc123xyz "}`); rec.Code != http.StatusOK {
		t.Fatalf("valid value: want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if store.settings.GA4ID != "G-ABC123XYZ" {
		t.Fatalf("value must be normalized, got %q", store.settings.GA4ID)
	}
	if got := b.cache.get(context.Background(), store); got.GA4ID != "G-ABC123XYZ" {
		t.Fatalf("cache must hold the saved value, got %+v", got)
	}
}
