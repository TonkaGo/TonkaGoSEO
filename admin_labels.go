package tonkagoseo

// Labels supplies editable Studio texts independently of site languages.
func (*seoBundle) Labels() map[string]map[string]string {
	out := map[string]map[string]string{"de": {}, "fr": {}, "it": {}, "es": {}}
	for key, row := range adminLabels {
		for i, lang := range []string{"de", "fr", "it", "es"} {
			out[lang][key] = row[i]
		}
	}
	return out
}

// English source -> German, French, Italian and Spanish.
var adminLabels = map[string][4]string{
	"). Leave fields empty to disable the service.": {"). Leere Felder schalten den Dienst aus.", "). Laissez les champs vides pour désactiver le service.", "). Lascia i campi vuoti per disattivare il servizio.", "). Deja los campos vacíos para desactivar el servicio."},
	"32 characters":       {"32 Zeichen", "32 caractères", "32 caratteri", "32 caracteres"},
	"All sites (default)": {"Alle Sites (Standard)", "Tous les sites (par défaut)", "Tutti i siti (default)", "Todos los sitios (por defecto)"},
	"Analytics":           {"Analytics", "Statistiques", "Statistiche", "Estadísticas"},
	"Applies to":          {"Gilt für", "S'applique à", "Si applica a", "Aplicaciones a"},
	"Audit":               {"Audit", "Vérification des comptes", "Audit", "Auditoría"},
	"Characters":          {"Zeichen", "caractères", "caratteri", "caracteres"},
	"Cloudflare Web Analytics: Beacon Tokens":                      {"Cloudflare Web Analytics: Beacon-Token", "Cloudflare Web Analytics : jetons de balises", "Cloudflare Web Analytics: Beacon Tokens", "Cloudflare Web Analytics: Tokens de Beacon"},
	"Could not load documents.":                                    {"Die Dokumente konnten nicht geladen werden.", "Impossible de charger les documents.", "Non poteva caricare i documenti.", "No podía cargar documentos."},
	"Description":                                                  {"Beschreibung", "Description", "Descrizione", "Descripción"},
	"Description appears on multiple pages":                        {"Beschreibung kommt auf mehreren Seiten vor", "La description apparaît sur plusieurs pages", "Descrizione appare su più pagine", "Descripción aparece en múltiples páginas"},
	"Enter the ID only. The snippet is added automatically to the": {"Nur die Kennung eintragen. Das Snippet wird automatisch in den", "Saisissez l'ID seulement. L'extrait est ajouté automatiquement à la", "Inserire l'ID solo. Lo snippet viene aggiunto automaticamente al", "Introduzca el ID solamente. El snippet se añade automáticamente al"},
	"Google Analytics 4 measurement ID":                            {"Google Analytics 4: Mess-ID", "ID de mesure Google Analytics 4", "ID di misura di Google Analytics 4", "ID de medición Google Analytics 4"},
	"Google Search Console verification (content value)":           {"Google Search Console: Verifizierung (content-Wert)", "Google Search Console vérification (valeur de contenu)", "Google Search Console verifica (valore contenuto)", "Google Search Console verification (content value)"},
	"Language":                  {"Sprache", "Langue", "Lingua", "Idioma"},
	"Manage SEO":                {"SEO verwalten", "Gérer le SEO", "Gestire la SEO", "Gestionar SEO"},
	"Matomo: Site ID":           {"Matomo: Site-ID", "Matomo: Site ID", "Matomo: Site ID", "Matomo: Site ID"},
	"Matomo: URL":               {"Matomo: URL", "Matomo: URL", "Matomo: URL", "Matomo: URL"},
	"Missing":                   {"Fehlt", "Manquant", "Mancante", "Falta"},
	"No published pages found.": {"Keine veröffentlichten Seiten gefunden.", "Aucune page publiée trouvée.", "Non sono state trovate pagine pubblicate.", "No hay páginas publicadas encontradas."},
	"Notes":                     {"Hinweise", "Remarques", "Note", "Notas"},
	"Only administrators can add a new address.": {"Eine neue Adresse dürfen nur Administratoren eintragen.", "Seuls les administrateurs peuvent ajouter une nouvelle adresse.", "Solo gli amministratori possono aggiungere un nuovo indirizzo.", "Sólo los administradores pueden agregar una nueva dirección."},
	"Page":              {"Seite", "Page", "Pagina", "Página"},
	"Pages checked":     {"Seiten geprüft", "Pages vérifiées", "Pagine controllate", "Páginas revisadas"},
	"Plausible: Domain": {"Plausible: Domain", "Plausible: Domain", "Plausible: Domain", "Plausible: Domain"},
	"Recommended":       {"empfohlen", "recommandé", "consigliato", "recomendado"},
	"Reset to default":  {"Auf Standard zurücksetzen", "Réinitialiser", "Ripristina predefinito", "Restablecer"},
	"Review":            {"Prüfen", "À vérifier", "Da verificare", "Revisar"},
	"SEO audit":         {"SEO-Audit", "Audit SEO", "Analisi SEO", "Auditoría SEO"},
	"SEO audit and analytics snippets for TonkaGo": {"SEO-Prüfung und Analyse-Skripte für TonkaGo", "Extraits d'audit et d'analyse SEO pour TonkaGo", "Snippet di audit e analisi SEO per TonkaGo", "Snippets de auditoría y análisis SEO para TonkaGo"},
	"Save":                              {"Speichern", "Enregistrer", "Salva", "Guardar"},
	"Status":                            {"Status", "Statut", "Stato", "Estado"},
	"Title":                             {"Titel", "Titre", "Titolo", "Título"},
	"Title appears on multiple pages":   {"Titel kommt auf mehreren Seiten vor", "Le titre apparaît sur plusieurs pages", "Il titolo appare su più pagine", "Título aparece en múltiples páginas"},
	"Too long":                          {"zu lang", "Trop long", "Troppo lungo", "Demasiado largo"},
	"Too short":                         {"zu kurz", "Trop court", "Troppo breve", "Demasiado corto"},
	"of public pages (the layout needs": {"öffentlicher Seiten eingefügt (Layout mit", "des pages publiques (le modèle doit inclure", "delle pagine pubbliche (il layout richiede", "de las páginas públicas (la plantilla requiere"},
}
