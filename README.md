# TonkaGoSEO

SEO-Bundle für [TonkaGo](https://github.com/TonkaGo/TonkaGoCore): Es prüft Titel
und Beschreibungen aller Seiten und bindet Analytics ein, ohne dass jemand
Code in ein Template kopiert.

Im Studio erscheint dafür der Menüpunkt **SEO** mit zwei Seiten.

## Einbauen

1. Bundle in `cmd/tonkago/main.go` registrieren und das Image neu bauen:

   ```go
   import tonkagoseo "github.com/TonkaGo/TonkaGoSEO"

   tonkago.Run(os.Args[1:], os.Stdout,
   	tonkago.WithBundle(tonkagoseo.Bundle()),
   )
   ```

2. Im Layout muss im `<head>` diese Zeile stehen. Ohne sie fehlen die SEO-Tags
   des Cores und die Snippets des Bundles:

   ```html
   <head>
     {{ .Doc.SeoHead }}
   </head>
   ```

3. Rolle unter **Rollen & Rechte** das Recht `seo.manage` geben.

Die Tabelle `seo_settings` legt das Bundle beim Start selbst an.

## SEO-Prüfung

Die Seite listet alle veröffentlichten Seiten und markiert, was fehlt:

| Prüfung | Titel | Beschreibung |
|---|---|---|
| fehlt | ja | ja |
| Länge | 30–60 Zeichen | 70–160 Zeichen |
| doppelt innerhalb einer Sprache | ja | ja |

Geändert werden die Texte im Editor der jeweiligen Seite. Tote Links, Alt-Texte und Überschriften
prüft das Bundle [TonkaGoAI](https://github.com/TonkaGo/TonkaGoAI).

## Analytics

Nur die Kennung eintragen, das Snippet baut das Bundle:

| Dienst | Kennung | Beispiel |
|---|---|---|
| Plausible | Domain | `example.com` |
| Google Analytics 4 | Mess-ID | `G-ABC1234567` |
| Matomo | Adresse und Site-ID | `https://matomo.example.com/`, `1` |
| Cloudflare Web Analytics | Token | 32 Zeichen, 0–9 und a–f |
| Google Search Console | Bestätigungscode | Inhalt des Meta-Tags |

Ungültige Werte lehnt das Bundle ab, freien Code nimmt es nicht an. Eine neue
Matomo-Adresse dürfen nur Administratoren eintragen, weil von dort ein Skript auf
jede öffentliche Seite geladen wird.

**Mehrere Websites:** Der Standard gilt überall. Eine Website kann eigene Werte
bekommen und kehrt mit dem Löschen zum Standard zurück. Änderungen erscheinen
nach höchstens 60 Sekunden, auf statischen Seiten nach dem nächsten Erzeugen.

Ein Cookie-Banner bringt das Bundle nicht mit. Ob dein Dienst eine Einwilligung
braucht, musst du selbst klären.

## Schnittstelle

Mit Anmeldung und CSRF-Token wie in der
[Admin-API](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/api.md):

| Aufruf | Wirkung |
|---|---|
| `GET /admin/plugins/seo/analytics/api?site=KEY` | Werte lesen |
| `PUT /admin/plugins/seo/analytics/api?site=KEY` | Werte speichern |
| `DELETE /admin/plugins/seo/analytics/api?site=KEY` | eigene Werte der Website löschen |

`KEY` ist der Schlüssel der Website. Ohne `site` gelten Lesen und Speichern für
den Standard.

```json
{
  "plausible_domain": "example.com",
  "ga4_id": "",
  "matomo_url": "",
  "matomo_site_id": "",
  "cloudflare_token": "",
  "google_verification": ""
}
```

## Was woanders liegt

- **robots.txt:** im Studio in den Website-Einstellungen.
- **Titel, Beschreibung, Canonical, Robots einer Seite:** im Editor der Seite.

## Entwicklung

```bash
gofmt -l . && go vet ./... && go test ./...
```

Migrationen beginnen bei `920001`, damit sie sich nicht mit denen des Cores
überschneiden.

## Lizenz

**PolyForm Shield 1.0.0** – siehe [LICENSE](LICENSE). Kommerzielle Nutzung erlaubt, Konkurrenzprodukte untersagt. Der Name "TonkaGo" ist Marke, siehe [TRADEMARK.md](TRADEMARK.md).
