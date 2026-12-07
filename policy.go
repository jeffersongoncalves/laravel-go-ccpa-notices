package ccpanotices

import (
	"context"
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/jeffersongoncalves/laravel-go-ccpa"
)

// Locale is the language of the notices.
type Locale string

const (
	En Locale = "en"
	Es Locale = "es"
)

// Links are where the links go; a link without a URL isn't shown.
type Links struct {
	// Requests is where consumers submit requests to know, delete or correct.
	Requests string
	// OptOut is "Do Not Sell or Share My Personal Information".
	OptOut string
	// Limit is "Limit the Use of My Sensitive Personal Information".
	Limit string
	// Policy is the privacy policy (for the notice at collection).
	Policy string
}

type texts struct {
	title, updatedAt, intro, collected, none, sensitive, processing, purpose, categories, sources,
	recipients, retention, saleSharing, noSale, sold, shared, minors, rights, noDiscrimination,
	agent, how, requestsLink, doNotSell, limit, noticeTitle, noticeCollect, noticePurposes,
	noticeSold, noticePolicy string
	rightsList []string
	// labels are the PI categories and the recipient roles.
	labels map[string]string
}

var en = texts{
	title:            "Privacy policy",
	updatedAt:        "Last updated on :date.",
	intro:            "This policy explains how :name collects, uses, sells and shares your personal information, and the rights you have under the California Consumer Privacy Act.",
	collected:        "Personal information we collected in the past 12 months",
	none:             "None.",
	sensitive:        "Sensitive personal information: :categories.",
	processing:       "Why we collect it",
	purpose:          "Business or commercial purpose",
	categories:       "Categories",
	sources:          "Where it comes from",
	recipients:       "Who we disclose it to",
	retention:        "How long we keep it",
	saleSharing:      "Sale and sharing",
	noSale:           "We do not sell or share your personal information.",
	sold:             "In the past 12 months we sold these categories: :categories.",
	shared:           "In the past 12 months we shared these categories for cross-context behavioral advertising: :categories.",
	minors:           "We do not sell or share the personal information of consumers we know are under 16 without their (or, under 13, their parent's) opt-in consent.",
	rights:           "Your rights",
	noDiscrimination: "We will not discriminate against you for exercising these rights.",
	agent:            "You can use an authorized agent to make a request on your behalf. We will verify your identity before acting on a request to know, delete or correct.",
	how:              "To make a request:",
	requestsLink:     "Submit a request",
	doNotSell:        "Do Not Sell or Share My Personal Information",
	limit:            "Limit the Use of My Sensitive Personal Information",
	noticeTitle:      "Notice at collection",
	noticeCollect:    "We collect these categories of personal information: :categories.",
	noticePurposes:   "We use them for: :purposes.",
	noticeSold:       "We sell or share some of this information. You can opt out at any time.",
	noticePolicy:     "Read our privacy policy, including how long we keep each category",
	rightsList: []string{
		"Know what personal information we collect, use, disclose, sell and share, and get a copy of it",
		"Delete the personal information we collected from you",
		"Correct inaccurate personal information",
		"Opt out of the sale or sharing of your personal information",
		"Limit the use and disclosure of your sensitive personal information",
	},
	labels: map[string]string{
		string(ccpa.Identifiers):              "Identifiers",
		string(ccpa.CustomerRecords):          "Customer records",
		string(ccpa.ProtectedClassifications): "Protected classifications",
		string(ccpa.Commercial):               "Commercial information",
		string(ccpa.Biometric):                "Biometric information",
		string(ccpa.InternetActivity):         "Internet or network activity",
		string(ccpa.Geolocation):              "Geolocation data",
		string(ccpa.Sensory):                  "Sensory data",
		string(ccpa.Professional):             "Professional or employment information",
		string(ccpa.Education):                "Education information",
		string(ccpa.Inferences):               "Inferences",
		"service_provider":                    "service provider",
		"contractor":                          "contractor",
		"third_party":                         "third party",
	},
}

var es = texts{
	title:            "Política de privacidad",
	updatedAt:        "Última actualización: :date.",
	intro:            "Esta política explica cómo :name recopila, usa, vende y comparte su información personal, y los derechos que usted tiene según la Ley de Privacidad del Consumidor de California.",
	collected:        "Información personal que recopilamos en los últimos 12 meses",
	none:             "Ninguna.",
	sensitive:        "Información personal sensible: :categories.",
	processing:       "Por qué la recopilamos",
	purpose:          "Finalidad comercial o empresarial",
	categories:       "Categorías",
	sources:          "De dónde proviene",
	recipients:       "A quién la divulgamos",
	retention:        "Cuánto tiempo la conservamos",
	saleSharing:      "Venta y uso compartido",
	noSale:           "No vendemos ni compartimos su información personal.",
	sold:             "En los últimos 12 meses vendimos estas categorías: :categories.",
	shared:           "En los últimos 12 meses compartimos estas categorías para publicidad conductual entre contextos: :categories.",
	minors:           "No vendemos ni compartimos la información personal de consumidores que sabemos menores de 16 años sin su consentimiento expreso (o, si son menores de 13, el de sus padres).",
	rights:           "Sus derechos",
	noDiscrimination: "No lo discriminaremos por ejercer estos derechos.",
	agent:            "Puede usar un agente autorizado para presentar una solicitud en su nombre. Verificaremos su identidad antes de atender una solicitud de saber, eliminar o corregir.",
	how:              "Para presentar una solicitud:",
	requestsLink:     "Enviar una solicitud",
	doNotSell:        "No vender ni compartir mi información personal",
	limit:            "Limitar el uso de mi información personal sensible",
	noticeTitle:      "Aviso en el momento de la recopilación",
	noticeCollect:    "Recopilamos estas categorías de información personal: :categories.",
	noticePurposes:   "Las usamos para: :purposes.",
	noticeSold:       "Vendemos o compartimos parte de esta información. Puede excluirse en cualquier momento.",
	noticePolicy:     "Lea nuestra política de privacidad, incluido cuánto tiempo conservamos cada categoría",
	rightsList: []string{
		"Saber qué información personal recopilamos, usamos, divulgamos, vendemos y compartimos, y obtener una copia",
		"Eliminar la información personal que recopilamos de usted",
		"Corregir información personal inexacta",
		"Excluirse de la venta o el uso compartido de su información personal",
		"Limitar el uso y la divulgación de su información personal sensible",
	},
	labels: map[string]string{
		string(ccpa.Identifiers):              "Identificadores",
		string(ccpa.CustomerRecords):          "Registros de clientes",
		string(ccpa.ProtectedClassifications): "Clasificaciones protegidas",
		string(ccpa.Commercial):               "Información comercial",
		string(ccpa.Biometric):                "Información biométrica",
		string(ccpa.InternetActivity):         "Actividad en internet o en la red",
		string(ccpa.Geolocation):              "Datos de geolocalización",
		string(ccpa.Sensory):                  "Datos sensoriales",
		string(ccpa.Professional):             "Información profesional o laboral",
		string(ccpa.Education):                "Información educativa",
		string(ccpa.Inferences):               "Inferencias",
		"service_provider":                    "proveedor de servicios",
		"contractor":                          "contratista",
		"third_party":                         "tercero",
	},
}

func textsOf(locale Locale) *texts {
	if locale == Es {
		return &es
	}
	return &en
}

func (t *texts) label(key string) string {
	if label, ok := t.labels[key]; ok {
		return label
	}
	return key
}

func (t *texts) labelsOf(categories []ccpa.PICategory) string {
	labels := make([]string, len(categories))
	for i, c := range categories {
		labels[i] = t.label(string(c))
	}
	return strings.Join(labels, ", ")
}

var e = html.EscapeString

func link(url, label string) string { return fmt.Sprintf(`<a href="%s">%s</a>`, e(url), e(label)) }

// OptOutLinks are the opt-out links you must post: "Do Not Sell or Share" when you sell or
// share, "Limit the Use" when you collect sensitive personal information (§1798.135(a)). Empty
// when none applies.
func OptOutLinks(ctx context.Context, locale Locale, links Links) string {
	t := textsOf(locale)
	var inner string
	if links.OptOut != "" && SellsOrShares(ctx) {
		inner += link(links.OptOut, t.doNotSell)
	}
	if links.Limit != "" && CollectsSensitive(ctx) {
		inner += link(links.Limit, t.limit)
	}
	if inner == "" {
		return ""
	}
	return `<nav class="ccpa-opt-out-links">` + inner + "</nav>"
}

// PrivacyPolicy renders the privacy policy (§1798.130(a)(5); Regulations §7011) as an HTML
// <article class="ccpa-privacy-policy">: categories collected and sensitive, each purpose, sale
// and sharing, the consumer rights, how to make a request and the opt-out links.
func (p *Package) PrivacyPolicy(ctx context.Context, locale Locale, links Links) (string, error) {
	t := textsOf(locale)
	d, err := p.Export(ctx)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }

	w(`<article class="ccpa-privacy-policy"><h2>%s</h2>`, e(t.title))
	if !d.UpdatedAt.IsZero() {
		w("<p>%s</p>", e(strings.ReplaceAll(t.updatedAt, ":date", d.UpdatedAt.Format("01/02/2006"))))
	}
	if d.Business.Name != "" {
		w("<p>%s</p>", e(strings.ReplaceAll(t.intro, ":name", d.Business.Name)))
	}

	w("<section><h3>%s</h3>", e(t.collected))
	if len(d.Categories) == 0 {
		w("<p>%s</p>", e(t.none))
	} else {
		w("<p>%s</p>", e(t.labelsOf(d.Categories)))
	}
	if len(d.Sensitive) > 0 {
		w("<p>%s</p>", e(strings.ReplaceAll(t.sensitive, ":categories", t.labelsOf(d.Sensitive))))
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.processing))
	entry := func(term, value string) { w("<dt>%s</dt><dd>%s</dd>", e(term), e(value)) }
	for _, a := range d.Activities {
		w("<section><h4>%s</h4><dl>", e(a.Name))
		entry(t.purpose, a.Purpose)
		var categories []string
		for _, c := range a.Categories {
			categories = append(categories, t.label(string(c)))
		}
		if categories = append(categories, a.DataCategories...); len(categories) > 0 {
			entry(t.categories, strings.Join(categories, ", "))
		}
		if len(a.Sources) > 0 {
			entry(t.sources, strings.Join(a.Sources, ", "))
		}
		if len(a.Recipients) > 0 {
			var names []string
			for _, r := range a.Recipients {
				if r.Role == "" {
					names = append(names, r.Name)
				} else {
					names = append(names, r.Name+" ("+t.label(r.Role)+")")
				}
			}
			entry(t.recipients, strings.Join(names, ", "))
		}
		if a.Retention != "" {
			entry(t.retention, a.Retention)
		}
		out.WriteString("</dl></section>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.saleSharing))
	if len(d.Sold) == 0 && len(d.Shared) == 0 {
		w("<p>%s</p>", e(t.noSale))
	} else {
		if len(d.Sold) > 0 {
			w("<p>%s</p>", e(strings.ReplaceAll(t.sold, ":categories", t.labelsOf(d.Sold))))
		}
		if len(d.Shared) > 0 {
			w("<p>%s</p>", e(strings.ReplaceAll(t.shared, ":categories", t.labelsOf(d.Shared))))
		}
		w("<p>%s</p>", e(t.minors))
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3><ul>", e(t.rights))
	for _, right := range t.rightsList {
		w("<li>%s</li>", e(right))
	}
	w("</ul><p>%s</p><p>%s</p><p>%s", e(t.noDiscrimination), e(t.agent), e(t.how))
	if links.Requests != "" {
		out.WriteString(" " + link(links.Requests, t.requestsLink))
	}
	for _, value := range []string{d.Business.TollFreeNumber, d.Business.Contact} {
		if value != "" {
			w(" &middot; %s", e(value))
		}
	}
	out.WriteString("</p>" + OptOutLinks(ctx, locale, links) + "</section></article>")
	return out.String(), nil
}

// NoticeAtCollection renders the notice at collection (Regulations §7012) as an HTML
// <aside class="ccpa-notice-at-collection">: the categories collected, the purposes, whether you
// sell or share, the policy link and the opt-out links.
func (p *Package) NoticeAtCollection(ctx context.Context, locale Locale, links Links) (string, error) {
	t := textsOf(locale)
	d, err := p.Export(ctx)
	if err != nil {
		return "", err
	}
	var purposes []string
	for _, a := range d.Activities {
		if !slices.Contains(purposes, a.Purpose) {
			purposes = append(purposes, a.Purpose)
		}
	}
	sale := t.noticeSold
	if len(d.Sold) == 0 && len(d.Shared) == 0 {
		sale = t.noSale
	}
	var out strings.Builder
	fmt.Fprintf(&out, `<aside class="ccpa-notice-at-collection"><strong>%s</strong>`, e(t.noticeTitle))
	for _, line := range []string{
		strings.ReplaceAll(t.noticeCollect, ":categories", dash(t.labelsOf(d.Categories))),
		strings.ReplaceAll(t.noticePurposes, ":purposes", dash(strings.Join(purposes, "; "))),
		sale,
	} {
		fmt.Fprintf(&out, "<p>%s</p>", e(line))
	}
	if links.Policy != "" {
		out.WriteString("<p>" + link(links.Policy, t.noticePolicy) + "</p>")
	}
	out.WriteString(OptOutLinks(ctx, locale, links) + "</aside>")
	return out.String(), nil
}
