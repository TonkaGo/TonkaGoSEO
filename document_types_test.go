package tonkagoseo

import (
	"context"
	"github.com/TonkaGo/TonkaGoCore/bundle"
	"net/http"
	"net/http/httptest"
	"testing"
)

type auditHost struct{ bundle.Host }

func (auditHost) AccessFromRequest(*http.Request) (bundle.Access, error) { return bundle.Access{}, nil }
func (auditHost) ListDocuments(_ context.Context, _ bundle.Access, f bundle.DocumentFilter) (bundle.DocumentPage, error) {
	if f.Type != "document" || f.Published == nil || !*f.Published || f.Page != 1 {
		return bundle.DocumentPage{}, nil
	}
	return bundle.DocumentPage{Items: []bundle.Document{{Type: bundle.DocumentTypeDocument, Published: true}}, Total: 1}, nil
}
func TestAuditCollectsCurrentDocuments(t *testing.T) {
	b := &seoBundle{host: auditHost{}}
	rows, err := b.collectDocuments(httptest.NewRequest("GET", "/", nil))
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v %v", rows, err)
	}
}
