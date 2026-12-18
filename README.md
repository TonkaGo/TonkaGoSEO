# TonkaGoSEO

SEO-Bundle für TonkaGo: Audit der SEO-Texte aller Seiten und Analytics-/
Verifizierungs-Snippets für den `<head>`.

Registrierung im Projekt-Binary:

```go
tonkago.WithBundle(tonkagoseo.Bundle())
```

Im Layout muss `{{ .Doc.SeoHead }}` stehen, sonst erscheinen weder die
SEO-Tags des Cores noch die Snippets des Bundles.

## Umfang

1. **Audit** (`/admin/plugins/seo`): alle veröffentlichten Seiten mit Titel
   und Beschreibung; Ampel für fehlend, zu kurz/lang (30–60 bzw. 70–160
   Zeichen) und doppelt (je Sprache).
2. **Analytics** (`/admin/plugins/seo/analytics`): nur Kennung eintragen
   (Plausible, Google Analytics 4, Matomo, Cloudflare Web Analytics,
   Search-Console-Verifizierung). Werte werden streng geprüft; das Snippet
   wird nur aus gültigen Werten gebaut (`tonkago.HeadProvider`).

Rechte: `seo.manage`. Eigene Tabelle `seo_settings` (Migration `920001`;
Versionsnummern unter der Core-Reihe werden vom Core als „angewendet"
übernommen, deshalb hohe Nummern wie beim AI-Bundle).

## Nicht im Bundle

- **robots.txt-Verwaltung**: liegt im Studio (Core, Website-Einstellung
  `robots_txt`).
- **Dashboard-Statistiken** (Besucher, Top-Seiten): offen, braucht eine
  Ablage für API-Tokens und `tonkago.DashboardProvider`.
- **Canonical, Robots, OG-Bild im Audit**: `bundle.Document` liefert die
  Felder noch nicht.

Vorbild für den Aufbau: `TonkaGoNewsletter` und `TonkaGoShop`.

## Lizenz

**PolyForm Shield 1.0.0** – siehe [LICENSE](LICENSE). Kommerzielle Nutzung erlaubt, Konkurrenzprodukte untersagt. Der Name "TonkaGo" ist Marke, siehe [TRADEMARK.md](TRADEMARK.md).
