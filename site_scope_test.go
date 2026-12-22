package tonkagoseo

import (
	"context"
	"github.com/TonkaGo/TonkaGoCore/bundle"
	"net/http"
	"net/http/httptest"
	"testing"
)

type siteTestHost struct {
	bundle.Host
	reads []int64
}

func (h *siteTestHost) AccessFromRequest(*http.Request) (bundle.Access, error) {
	return bundle.Access{}, nil
}
func (h *siteTestHost) ListDocuments(_ context.Context, _ bundle.Access, f bundle.DocumentFilter) (bundle.DocumentPage, error) {
	if !f.IncludeSite {
		return bundle.DocumentPage{}, nil
	}
	return bundle.DocumentPage{PerPage: 500, Total: 2, Items: []bundle.Document{
		{ID: 1, SiteKey: "first", Type: bundle.DocumentTypeDocument, Path: "/a", Published: true},
		{ID: 2, SiteKey: "second", Type: bundle.DocumentTypeDocument, Path: "/b", Published: true},
	}}, nil
}

func TestSiteAuditSelection(t *testing.T) {
	b := &seoBundle{host: &siteTestHost{}}
	for _, q := range []struct {
		query  string
		status int
	}{{"site=missing", 404}, {"site=first&site=second", 400}, {"site=second", 200}} {
		w := httptest.NewRecorder()
		b.serveAudit(w, httptest.NewRequest("GET", "/admin/plugins/seo?"+q.query, nil))
		if w.Code != q.status {
			t.Fatal(q, w.Code, w.Body.String())
		}
	}
	title := "A sufficiently long title for testing"
	a := bundle.Document{SiteKey: "one", SeoTitle: title}
	c := a
	c.SiteKey = "two"
	if len(Audit([]bundle.Document{a, c})[0].Issues) >= len(Audit([]bundle.Document{a, a})[0].Issues) {
		t.Fatal("site boundaries lost")
	}
}
