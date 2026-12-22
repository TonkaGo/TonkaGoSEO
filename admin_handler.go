package tonkagoseo

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"github.com/TonkaGo/TonkaGoCore/bundle"
	seoadmin "github.com/TonkaGo/TonkaGoSEO/admin"
)

const (
	pathAudit     = "/admin/plugins/seo"
	pathAnalytics = "/admin/plugins/seo/analytics"
	pathAPI       = "/admin/plugins/seo/analytics/api"
	pathStatic    = "/admin/plugins/seo/static/"
	maxBodyBytes  = 8 << 10
)

type pageData struct {
	Site     string
	Sites    map[string]bool
	Version  string
	Title    string
	Icon     string
	Active   string
	Rows     []Row
	Summary  Summary
	Failed   string
	Settings Settings
}

func (b *seoBundle) serveAdmin(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case strings.HasPrefix(path, strings.TrimSuffix(pathStatic, "/")+"/"):
		serveStatic(w, r, strings.TrimPrefix(path, pathStatic))
	case path == pathAudit:
		b.serveAudit(w, r)
	case path == pathAnalytics:
		b.serveAnalytics(w, r)
	case path == pathAPI:
		b.serveAPI(w, r)
	default:
		http.NotFound(w, r)
	}
}

var staticTypes = map[string]string{
	"seo.css":      "text/css; charset=utf-8",
	"analytics.js": "text/javascript; charset=utf-8",
}

func serveStatic(w http.ResponseWriter, r *http.Request, name string) {
	ct, ok := staticTypes[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(seoadmin.Files, "static/"+name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	_, _ = w.Write(data)
}

func (b *seoBundle) serveAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, bundle.Translator(r)("Method not allowed."), http.StatusMethodNotAllowed)
		return
	}
	data := pageData{Version: BundleManifest.Version, Title: "SEO audit", Icon: "travel_explore", Active: "audit"}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query["site"]) > 1 {
		http.Error(w, bundle.Translator(r)("Invalid site selection."), http.StatusBadRequest)
		return
	}
	docs, err := b.collectDocuments(r)
	if err != nil {
		data.Failed = "Could not load documents."
	} else {
		data.Site = query.Get("site")
		data.Sites = map[string]bool{}
		selected := docs[:0]
		for _, doc := range docs {
			if doc.SiteKey != "" {
				data.Sites[doc.SiteKey] = true
			}
			if data.Site == "" || data.Site == doc.SiteKey {
				selected = append(selected, doc)
			}
		}
		if data.Site != "" && !data.Sites[data.Site] {
			http.NotFound(w, r)
			return
		}
		data.Rows = localizedAudit(selected, bundle.Translator(r))
		data.Summary = Summarize(data.Rows)
	}
	renderPage(w, r, "audit.html", data)
}

// collectDocuments reads every published page the studio user may
// view, page by page, through the rights-scoped host API.
func (b *seoBundle) collectDocuments(r *http.Request) ([]bundle.Document, error) {
	b.mu.Lock()
	host := b.host
	b.mu.Unlock()
	if host == nil {
		return nil, errNoHost
	}
	access, err := host.AccessFromRequest(r)
	if err != nil {
		return nil, err
	}
	published := true
	var docs []bundle.Document
	err = bundle.EachDocument(r.Context(), host, access.ForSitePermission("seo.manage"), bundle.DocumentFilter{
		IncludeSite: true, Type: bundle.DocumentTypeDocument, Published: &published,
	}, func(doc bundle.Document) bool { docs = append(docs, doc); return true })
	if err != nil {
		return nil, err
	}
	return docs, nil
}

func (b *seoBundle) serveAnalytics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, bundle.Translator(r)("Method not allowed."), http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, r, "analytics.html", pageData{Version: BundleManifest.Version, Title: "Analytics", Icon: "monitoring", Active: "analytics"})
}

// scopeResponse is the API answer for one scope. Own is false when a
// site shows the inherited default settings.
type scopeResponse struct {
	Site     string   `json:"site"`
	Own      bool     `json:"own"`
	Settings Settings `json:"settings"`
}

func (b *seoBundle) serveAPI(w http.ResponseWriter, r *http.Request) {
	store, err := b.settingsStore()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": bundle.Translator(r)("Could not load settings.")})
		return
	}
	scope := r.URL.Query().Get("site")
	if caller, ok := bundle.RequestAccess(r); ok && !caller.HasSiteKey("seo.manage", scope) {
		http.Error(w, bundle.Translator(r)("Access denied."), http.StatusForbidden)
		return
	}
	if !validScope(scope) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": bundle.Translator(r)("Invalid site key.")})
		return
	}
	switch r.Method {
	case http.MethodGet:
		all, err := store.LoadAll(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": bundle.Translator(r)("Could not load settings.")})
			return
		}
		// A site without its own settings shows the default ones.
		s, own := resolve(all, scope)
		writeJSON(w, http.StatusOK, scopeResponse{Site: scope, Own: own, Settings: s})
	case http.MethodDelete:
		if scope == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": bundle.Translator(r)("Clear the fields to reset the defaults.")})
			return
		}
		if err := store.Delete(r.Context(), scope); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": bundle.Translator(r)("Could not reset settings.")})
			return
		}
		b.cache.invalidate()
		all, err := store.LoadAll(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": bundle.Translator(r)("Could not load settings.")})
			return
		}
		s, own := resolve(all, scope)
		writeJSON(w, http.StatusOK, scopeResponse{Site: scope, Own: own, Settings: s})
	case http.MethodPut:
		var s Settings
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&s); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": bundle.Translator(r)("Invalid request.")})
			return
		}
		s.Normalize()
		if errs := s.Validate(); len(errs) > 0 {
			t := bundle.Translator(r)
			for field, label := range errs {
				errs[field] = t(label)
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": bundle.Translator(r)("Check the highlighted fields."), "errors": errs})
			return
		}
		if err := b.checkScriptOrigin(r, store, s); err != nil {
			if !errors.Is(err, errScriptOrigin) {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": bundle.Translator(r)("Could not validate settings.")})
				return
			}
			writeJSON(w, http.StatusForbidden, map[string]any{"error": bundle.Translator(r)("Check the highlighted fields."),
				"errors": map[string]string{"matomo_url": bundle.Translator(r)("Only admins can set a new Matomo URL.")}})
			return
		}
		if err := store.Save(r.Context(), scope, s); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": bundle.Translator(r)("Could not save settings.")})
			return
		}
		b.cache.invalidate()
		writeJSON(w, http.StatusOK, scopeResponse{Site: scope, Own: true, Settings: s})
	default:
		http.Error(w, bundle.Translator(r)("Method not allowed."), http.StatusMethodNotAllowed)
	}
}

var errScriptOrigin = errors.New("Eine neue Matomo-Adresse dürfen nur Administratoren eintragen.")

// checkScriptOrigin keeps the choice of a script server with the
// administrators: Matomo loads its script from the given address into
// every public page. All other services have a fixed address. An address
// that is already in use for one of the sites is free for everyone.
func (b *seoBundle) checkScriptOrigin(r *http.Request, store settingsStore, s Settings) error {
	if s.MatomoURL == "" {
		return nil
	}
	all, err := store.LoadAll(r.Context())
	if err != nil {
		return err
	}
	for _, stored := range all {
		if strings.TrimSuffix(stored.MatomoURL, "/") == strings.TrimSuffix(s.MatomoURL, "/") {
			return nil
		}
	}
	b.mu.Lock()
	host := b.host
	b.mu.Unlock()
	if host == nil {
		return errNoHost
	}
	access, err := host.AccessFromRequest(r)
	if err != nil {
		return err
	}
	if !access.IsAdmin() {
		return errScriptOrigin
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func renderPage(w http.ResponseWriter, r *http.Request, name string, data pageData) {
	t := bundle.Translator(r)
	lang := func() string {
		if lang := r.Header.Get("X-Tonkago-Language"); lang != "" {
			return lang
		}
		return "en"
	}
	w.Header().Set("Cache-Control", "private, no-store")
	tmpl, err := template.New("layout.html").Funcs(template.FuncMap{"t": t, "lang": lang}).ParseFS(seoadmin.Files, "templates/layout.html", "templates/"+name)
	if err != nil {
		http.Error(w, bundle.Translator(r)("Could not load template."), http.StatusInternalServerError)
		return
	}
	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, "layout.html", data); err != nil {
		http.Error(w, bundle.Translator(r)("Could not render template."), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(out.Bytes())
}
