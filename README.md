# TonkaGoSEO

> **Status: noch nicht umgesetzt.** Dieses Repo ist ein Platzhalter und eine
> Erinnerung. Der Core ist vorbereitet (siehe unten); das Bundle selbst fehlt.

SEO-Bundle für TonkaGo: Überblick über alle SEO-Inhalte, Anbindung an
Analyse-Tools und Statistik-Karten im Studio-Dashboard.

## Geplanter Umfang

1. **SEO-Übersicht** (Studio-Seite unter Admin): alle Dokumente mit Titel,
   Description, Canonical, Robots und OG-Bild; Audit mit Ampel (fehlend,
   doppelt, zu lang/kurz), filter- und sortierbar, Klick öffnet das Dokument.
2. **Analytics-Einstellungen** (eigene SEO-Seite): nur Key/ID angeben, das
   Snippet kommt automatisch in den `<head>` (Google Analytics 4, Matomo,
   Plausible, Cloudflare Web Analytics, Search-Console-Verifizierung).
3. **Statistiken im Dashboard**: Besucher, Top-Seiten, bei Cloudflare auch
   Anfragen und blockierte Angriffe. Zuerst Plausible und Cloudflare (ein
   Token genügt); Google Analytics braucht OAuth bzw. ein Service-Konto.
4. **robots.txt-Verwaltung für Multisite**: Editor je Site (mehrzeilig, Vorschau,
   Sitemap-Zeile automatisch), Vorlagen („alles erlauben", „alles sperren" für
   Staging, „Admin sperren"), Syntaxprüfung, Warnung bei gesperrter Produktiv-Site,
   Übersicht aller Sites. Gespeichert wird im Core als Website-Einstellung
   `robots_txt` (je Site oder global); `/robots.txt` liefert der Core schon.
5. Zugangsdaten verschlüsselt speichern, Abrufe cachen (Cron-Job), Rechte
   über `host.Can`.

## Was der Core schon bereitstellt

| Baustein | Zweck |
|---|---|
| `{{ .Doc.SeoHead }}` | Layout-Helfer: description, canonical, robots, Open Graph, Twitter-Card |
| `tonkago.HeadProvider` | das Bundle liefert Markup für den `<head>` (Analytics-Snippet) |
| `tonkago.DashboardProvider` | das Bundle liefert Karten für das Studio-Dashboard |
| `/robots.txt` | Standard plus Website-Einstellung `robots_txt` |
| `host.ListDocuments` / `GetDocument` | Dokumentdaten für die Übersicht |

Details: `docs/bundles.md` im Core (Abschnitt „SEO-Head und Dashboard-Karten").

## Offen vor dem Start

- Prüfen, ob `host.GetDocument` alle SEO-Felder liefert (Canonical, Robots,
  OG-Bild) oder ob der Core sie ergänzen muss.
- Bundle-Key, Manifest, Berechtigung (`seo.manage`) festlegen.
- Verschlüsselte Ablage von API-Tokens klären (Core-Secret-Store oder eigenes
  Feld mit Master-Key).

Vorbild für den Aufbau: `TonkaGoNewsletter` und `TonkaGoShop`.
