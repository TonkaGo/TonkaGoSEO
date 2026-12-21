# TonkaGoSEO

SEO bundle for [TonkaGo](https://github.com/TonkaGo/TonkaGoCore). It checks the titles
and descriptions of all pages and adds analytics without anybody copying code into a
template.

In the studio it adds two pages to the group **SEO**: **SEO-Audit** and **Analytics**.
Their texts are in German.

## Installation

1. Register the bundle in `cmd/tonkago/main.go` and rebuild the image:

   ```go
   import tonkagoseo "github.com/TonkaGo/TonkaGoSEO"

   tonkago.Run(os.Args[1:], os.Stdout,
   	tonkago.WithBundle(tonkagoseo.Bundle()),
   )
   ```

2. The layout must contain this line in the `<head>`. Without it the SEO tags of the
   core and the snippets of the bundle are missing:

   ```html
   <head>
     {{ .Doc.SeoHead }}
   </head>
   ```

3. Give a role the right `seo.manage` under **Roles & rights**.

The bundle creates its table `seo_settings` at startup.

## Check compatibility before interpreting results

The audit selects published pages using the Core document type `document` and respects the current account permissions.

## SEO check

For each published page returned by the host, the audit performs these checks.

| Check | Title | Description |
|---|---|---|
| missing | yes | yes |
| length | 30–60 characters | 70–160 characters |
| duplicate within one language | yes | yes |

The texts are changed in the editor of each page. Dead links, alt texts and headings
are checked by the bundle [TonkaGoAI](https://github.com/TonkaGo/TonkaGoAI).

## Analytics

Enter only the identifier; the bundle builds the snippet:

| Service | Identifier | Example |
|---|---|---|
| Plausible | domain | `example.com` |
| Google Analytics 4 | measurement ID | `G-ABC1234567` |
| Matomo | address and site ID | `https://matomo.example.com/`, `1` |
| Cloudflare Web Analytics | token | 32 characters, 0–9 and a–f |
| Google Search Console | verification code | content of the meta tag |

The bundle rejects invalid values and accepts no free code. Only administrators may
enter a new Matomo address, because a script is loaded from there into every public
page. An address that is already stored for one of the sites can be used by everyone
with the right `seo.manage`.

**Several sites:** the default applies everywhere. A site can get its own values and
returns to the default when they are deleted. Changes appear after 60 seconds at most,
on static pages after the next generation.

The bundle does not include a cookie banner. You have to find out yourself whether your
service needs a consent.

## API

With login and CSRF token as in the
[admin API](https://github.com/TonkaGo/TonkaGoCore/blob/main/docs/api.md):

| Call | Effect |
|---|---|
| `GET /admin/plugins/seo/analytics/api?site=KEY` | read the values |
| `PUT /admin/plugins/seo/analytics/api?site=KEY` | save the values; `403` for a new Matomo address without admin rights |
| `DELETE /admin/plugins/seo/analytics/api?site=KEY` | delete the own values of the site |

`KEY` is the key of the site. Without `site`, reading and saving apply to the default.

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

## What lives elsewhere

- **robots.txt:** in the studio, in the group **SEO** next to the pages of this bundle.
- **Title, description, canonical and robots of a page:** in the editor of the page.

## Development

```bash
gofmt -l . && go vet ./... && go test ./...
```

Migrations start at `920001` so that they do not overlap with those of the core.

## License

**PolyForm Shield 1.0.0**, see [LICENSE](LICENSE). Commercial use is allowed, competing products are not. The name "TonkaGo" is a trademark, see [TRADEMARK.md](TRADEMARK.md).

## Bundle translations

Run `tonkago translations install` after installing or updating bundles. This adds missing entries and keeps saved edits. In Studio, open **Translations**, select `studio`, then choose **Bundle · seo**. Edit a cell, save and reload the affected view. The explicit `--overwrite` option resets existing catalog entries across bundles and Core.

The bundle embeds `translations/studio.json`. Each English key maps to German, French, Italian and Spanish, in that order. Rebuild the application after changing the files. Studio labels follow the user profile language across sites. Site content and access rights are managed independently.

## Multisite reports

The report selector offers all accessible sites or a single site. The server derives these choices from documents you may view. An unknown site returns 404. Repeated site parameters return 400. Omit `site` for the existing combined report. Use `GET /admin/plugins/seo?site=KEY`. Each site and language has its own duplicate title and description checks. The report includes published documents only.

## Website roles

Scope `seo.manage` to limit audits and analytics configuration to the selected websites. Shared analytics defaults require an unrestricted grant. Document workspaces continue to apply.

## Large audits

The audit retrieves visible published documents with `bundle.EachDocument` in path order. The Core reads candidates in bounded batches and resolves site roots once per traversal. The audit retains the results to compare titles and descriptions within each site and language. A cancelled or failed scan does not produce a partial report.

## Shared Studio controls

The audit and analytics pages use the Studio site selector. The audit runs on form submission and its results can be sorted locally by column. The selector receives the same site options as the original form. Analytics settings still load through the site-specific API.

The [Studio iframe controls](https://github.com/TonkaGo/TonkaGoStudio/blob/main/docs/sdk-ui.md#controls-in-bundle-pages) load from the installed Studio build. Update Studio alongside this bundle to enable them. Older installations keep the HTML controls. No new permission or database migration is required.

## Studio error messages

The bundle ships Studio messages in `translations/studio.json`. Each English
label maps to German, French, Italian and Spanish, in that order. Rebuild the
host and run `tonkago translations install` to add missing entries. Existing
Studio edits survive this command. Edit the bundle’s entries in Studio under
Translations. Keep any named placeholders unchanged. The signed-in user’s
language determines the message language. Technical diagnostics and external
service responses can retain their original language.

## Error handling

When the settings store is unavailable, Studio returns a localized message with HTTP 503. The underlying storage error is not included in the response.
