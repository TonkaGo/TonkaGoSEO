package tonkagoseo

import (
	"html"
	"html/template"
	"regexp"
	"strings"
)

// Settings are the analytics and verification values the site owner
// maintains. Only plain identifiers are stored, never scripts: the
// head snippets are built from these values and nothing else, so an
// editor cannot inject markup through the settings. The Matomo address
// names the server of a script, so only administrators may introduce a
// new one (checkScriptOrigin).
type Settings struct {
	PlausibleDomain    string `json:"plausible_domain"`
	GA4ID              string `json:"ga4_id"`
	MatomoURL          string `json:"matomo_url"`
	MatomoSiteID       string `json:"matomo_site_id"`
	CloudflareToken    string `json:"cloudflare_token"`
	GoogleVerification string `json:"google_verification"`
}

var (
	reDomain       = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	reGA4          = regexp.MustCompile(`^G-[A-Z0-9]{4,20}$`)
	reMatomoURL    = regexp.MustCompile(`^https://[a-z0-9.-]+(:[0-9]{1,5})?(/[A-Za-z0-9._~/-]*)?$`)
	reSiteID       = regexp.MustCompile(`^[0-9]{1,9}$`)
	reCloudflare   = regexp.MustCompile(`^[a-f0-9]{32}$`)
	reVerification = regexp.MustCompile(`^[A-Za-z0-9_-]{20,100}$`)
)

// Normalize trims all values.
func (s *Settings) Normalize() {
	s.PlausibleDomain = strings.ToLower(strings.TrimSpace(s.PlausibleDomain))
	s.GA4ID = strings.ToUpper(strings.TrimSpace(s.GA4ID))
	s.MatomoURL = strings.TrimSpace(s.MatomoURL)
	s.MatomoSiteID = strings.TrimSpace(s.MatomoSiteID)
	s.CloudflareToken = strings.ToLower(strings.TrimSpace(s.CloudflareToken))
	s.GoogleVerification = strings.TrimSpace(s.GoogleVerification)
}

// Validate returns one German message for each invalid field, keyed by
// the JSON name of the field. Empty values are valid (feature off).
func (s Settings) Validate() map[string]string {
	errs := map[string]string{}
	if s.PlausibleDomain != "" && !reDomain.MatchString(s.PlausibleDomain) {
		errs["plausible_domain"] = "Bitte nur die Domain angeben, z. B. example.ch."
	}
	if s.GA4ID != "" && !reGA4.MatchString(s.GA4ID) {
		errs["ga4_id"] = "Die Mess-ID beginnt mit G-, z. B. G-ABC123XYZ."
	}
	if s.MatomoURL != "" || s.MatomoSiteID != "" {
		if !reMatomoURL.MatchString(s.MatomoURL) || strings.Contains(s.MatomoURL, "..") {
			errs["matomo_url"] = "Die Matomo-URL muss mit https:// beginnen, z. B. https://stats.example.ch/."
		}
		if !reSiteID.MatchString(s.MatomoSiteID) {
			errs["matomo_site_id"] = "Die Site-ID besteht nur aus Ziffern."
		}
	}
	if s.CloudflareToken != "" && !reCloudflare.MatchString(s.CloudflareToken) {
		errs["cloudflare_token"] = "Der Beacon-Token hat 32 Zeichen (a–f, 0–9)."
	}
	if s.GoogleVerification != "" && !reVerification.MatchString(s.GoogleVerification) {
		errs["google_verification"] = "Nur der content-Wert des Verifizierungs-Tags, ohne HTML."
	}
	return errs
}

// Snippet builds the markup for the <head> of a public page. Values
// that do not validate are skipped, so even a corrupt stored value
// can not produce script or attribute injection.
func (s Settings) Snippet() template.HTML {
	s.Normalize()
	invalid := s.Validate()
	var b strings.Builder

	if s.GoogleVerification != "" && invalid["google_verification"] == "" {
		b.WriteString(`<meta name="google-site-verification" content="` + html.EscapeString(s.GoogleVerification) + `">` + "\n")
	}
	if s.PlausibleDomain != "" && invalid["plausible_domain"] == "" {
		b.WriteString(`<script defer data-domain="` + html.EscapeString(s.PlausibleDomain) + `" src="https://plausible.io/js/script.js"></script>` + "\n")
	}
	if s.GA4ID != "" && invalid["ga4_id"] == "" {
		id := html.EscapeString(s.GA4ID)
		b.WriteString(`<script async src="https://www.googletagmanager.com/gtag/js?id=` + id + `"></script>` + "\n")
		b.WriteString(`<script>window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments);}gtag('js',new Date());gtag('config','` +
			template.JSEscapeString(s.GA4ID) + `');</script>` + "\n")
	}
	if s.MatomoURL != "" && s.MatomoSiteID != "" && invalid["matomo_url"] == "" && invalid["matomo_site_id"] == "" {
		base := s.MatomoURL
		if !strings.HasSuffix(base, "/") {
			base += "/"
		}
		b.WriteString(`<script>var _paq=window._paq=window._paq||[];_paq.push(['trackPageView']);_paq.push(['enableLinkTracking']);` +
			`(function(){var u='` + template.JSEscapeString(base) + `';_paq.push(['setTrackerUrl',u+'matomo.php']);` +
			`_paq.push(['setSiteId','` + template.JSEscapeString(s.MatomoSiteID) + `']);` +
			`var d=document,g=d.createElement('script'),s=d.getElementsByTagName('script')[0];` +
			`g.async=true;g.src=u+'matomo.js';s.parentNode.insertBefore(g,s);})();</script>` + "\n")
	}
	if s.CloudflareToken != "" && invalid["cloudflare_token"] == "" {
		b.WriteString(`<script defer src="https://static.cloudflareinsights.com/beacon.min.js" data-cf-beacon='{"token": "` +
			html.EscapeString(s.CloudflareToken) + `"}'></script>` + "\n")
	}
	return template.HTML(b.String())
}
