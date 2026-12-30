package tonkagoseo

import (
	"strings"
	"unicode/utf8"

	"github.com/TonkaGo/TonkaGoCore/bundle"
)

// Level ranks how serious an SEO issue is.
type Level int

const (
	LevelOK Level = iota
	LevelWarn
	LevelBad
)

// Class is the studio-pill modifier (is-success, is-warning, is-danger).
func (l Level) Class() string {
	switch l {
	case LevelBad:
		return "danger"
	case LevelWarn:
		return "warning"
	default:
		return "success"
	}
}

// Label is the source label of the traffic light.
func (l Level) Label() string {
	switch l {
	case LevelBad:
		return "Missing"
	case LevelWarn:
		return "Review"
	default:
		return "OK"
	}
}

// Recommended lengths (characters) of title and description.
const (
	titleMin       = 30
	titleMax       = 60
	descriptionMin = 70
	descriptionMax = 160
)

// Issue is one finding of the audit for one field of a document.
type Issue struct {
	Field   string
	Message string
	Level   Level
}

// Row is the audit result of one document.
type Row struct {
	Doc    bundle.Document
	Issues []Issue
	Level  Level
}

// Summary counts the rows per level.
type Summary struct {
	Total, OK, Warn, Bad int
}

// Audit checks title and description of every document: missing,
// too short, too long, or the same text on several pages of one
// language. It reads the documents only; nothing is written.
func Audit(docs []bundle.Document) []Row {
	return localizedAudit(docs, func(s string) string { return s })
}
func localizedAudit(docs []bundle.Document, t func(string) string) []Row {
	titles := map[string]int{}
	descriptions := map[string]int{}
	for _, d := range docs {
		if k := dupKey(d.SiteKey+"\x00"+d.Language, d.SeoTitle); k != "" {
			titles[k]++
		}
		if k := dupKey(d.SiteKey+"\x00"+d.Language, d.SeoDescription); k != "" {
			descriptions[k]++
		}
	}

	rows := make([]Row, 0, len(docs))
	for _, d := range docs {
		row := Row{Doc: d}
		row.add(checkLength(t, t("Title"), d.SeoTitle, titleMin, titleMax))
		row.add(checkLength(t, t("Description"), d.SeoDescription, descriptionMin, descriptionMax))
		if k := dupKey(d.SiteKey+"\x00"+d.Language, d.SeoTitle); k != "" && titles[k] > 1 {
			row.add(&Issue{Field: t("Title"), Message: t("Title appears on multiple pages"), Level: LevelWarn})
		}
		if k := dupKey(d.SiteKey+"\x00"+d.Language, d.SeoDescription); k != "" && descriptions[k] > 1 {
			row.add(&Issue{Field: t("Description"), Message: t("Description appears on multiple pages"), Level: LevelWarn})
		}
		rows = append(rows, row)
	}
	return rows
}

// Summarize counts the audit rows per level.
func Summarize(rows []Row) Summary {
	s := Summary{Total: len(rows)}
	for _, r := range rows {
		switch r.Level {
		case LevelBad:
			s.Bad++
		case LevelWarn:
			s.Warn++
		default:
			s.OK++
		}
	}
	return s
}

func (r *Row) add(i *Issue) {
	if i == nil {
		return
	}
	r.Issues = append(r.Issues, *i)
	if i.Level > r.Level {
		r.Level = i.Level
	}
}

func checkLength(t func(string) string, field, value string, shortest, longest int) *Issue {
	n := utf8.RuneCountInString(strings.TrimSpace(value))
	switch {
	case n == 0:
		return &Issue{Field: field, Message: field + ": " + t("Missing"), Level: LevelBad}
	case n < shortest:
		return &Issue{Field: field, Message: field + ": " + t("Too short") + " (" + itoa(n) + " " + t("Characters") + ", " + t("Recommended") + " " + itoa(shortest) + "–" + itoa(longest) + ")", Level: LevelWarn}
	case n > longest:
		return &Issue{Field: field, Message: field + ": " + t("Too long") + " (" + itoa(n) + " " + t("Characters") + ", " + t("Recommended") + " " + itoa(shortest) + "–" + itoa(longest) + ")", Level: LevelWarn}
	}
	return nil
}

func dupKey(language, text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return ""
	}
	return language + "\x00" + text
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
