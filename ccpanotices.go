// Package ccpanotices is CCPA/CPRA notices for Laravel for Go: register each business or
// commercial purpose with the laravel-go-ccpa models it uses, and get everything the privacy
// policy must disclose (Cal. Civ. Code §1798.130(a)(5); CCPA Regulations §7011): the categories
// collected, sensitive, sold and shared, per purpose with sources, recipients and retention.
// PrivacyPolicy, NoticeAtCollection and OptOutLinks render them in English or Spanish;
// ccpa:notices prints them and warns which links you must post.
package ccpanotices

import (
	"context"
	"encoding/json"
	"flag"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-ccpa"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Recipient is who the information is disclosed to. Role: service_provider, contractor or
// third_party.
type Recipient struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// ProcessingActivity is a stored business or commercial purpose.
type ProcessingActivity struct {
	ID             int64
	Name           string
	Purpose        string
	Consumers      *db.JSON[[]string]
	DataCategories *db.JSON[[]string]
	Models         *db.JSON[[]string]
	Sources        *db.JSON[[]string]
	Recipients     *db.JSON[[]Recipient]
	Retention      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (ProcessingActivity) TableName() string { return "ccpa_processing_activities" }

// Activity is a purpose to register.
type Activity struct {
	Name string
	// Purpose is the business or commercial purpose (§1798.140(e)).
	Purpose string
	// Consumers, such as customers, job applicants, website visitors.
	Consumers []string
	// DataCategories are free text, beside the declared columns of Models.
	DataCategories []string
	// Models are privacy model names: their declared columns join in.
	Models []string
	// Sources are categories of sources: directly from you, your devices, service providers...
	Sources    []string
	Recipients []Recipient
	// Retention is how long, or the criteria used to decide (§1798.100(a)(3)).
	Retention string
}

// Business is the business as the privacy policy names it.
type Business struct {
	// Name: CCPA_BUSINESS_NAME, default APP_NAME.
	Name string `json:"name,omitempty"`
	// Contact: CCPA_BUSINESS_CONTACT.
	Contact string `json:"contact,omitempty"`
	// TollFreeNumber: CCPA_TOLL_FREE_NUMBER. At least two methods to submit requests, including a
	// toll-free number unless you only operate online with a direct relationship (§1798.130(a)(1)).
	TollFreeNumber string `json:"toll_free_number,omitempty"`
}

// Config is the business.
type Config struct{ Business Business }

// Package registers the ccpa_processing_activities migration and ccpa:notices. Register
// laravel-go-ccpa too: the declared columns come from its privacy engine.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package { return &Package{configure: configure} }

// Register reads CCPA_BUSINESS_* and CCPA_TOLL_FREE_NUMBER, adds the migration, the command and
// the service.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{Business: Business{Name: env.String("CCPA_BUSINESS_NAME", app.Config().App.Name),
		Contact: env.String("CCPA_BUSINESS_CONTACT", ""), TollFreeNumber: env.String("CCPA_TOLL_FREE_NUMBER", "")}}
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Migrations(Migrations...)
	app.Commands(&NoticesCommand{})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

func jsonOf[T any](v T) *db.JSON[T] {
	j := db.NewJSON(v)
	return &j
}

// Add stores a purpose.
func (p *Package) Add(ctx context.Context, a Activity) (ProcessingActivity, error) {
	activity := ProcessingActivity{Name: a.Name, Purpose: a.Purpose, Consumers: jsonOf(a.Consumers),
		DataCategories: jsonOf(a.DataCategories), Models: jsonOf(a.Models), Sources: jsonOf(a.Sources),
		Recipients: jsonOf(a.Recipients)}
	if a.Retention != "" {
		activity.Retention = &a.Retention
	}
	err := model.Create(ctx, &activity)
	return activity, err
}

// Column is one declared column a purpose uses.
type Column struct {
	Table      string          `json:"table"`
	Column     string          `json:"column"`
	PICategory ccpa.PICategory `json:"pi_category,omitempty"`
	Sensitive  bool            `json:"sensitive"`
	Sold       bool            `json:"sold"`
	Shared     bool            `json:"shared"`
	Retention  string          `json:"retention,omitempty"`
}

// Purpose is a registered purpose with its declared columns.
type Purpose struct {
	Name      string   `json:"name"`
	Purpose   string   `json:"purpose"`
	Consumers []string `json:"consumers"`
	// Categories are the PI categories of its declared columns.
	Categories          []ccpa.PICategory `json:"categories"`
	DataCategories      []string          `json:"data_categories"`
	PersonalInformation []Column          `json:"personal_information"`
	Sources             []string          `json:"sources"`
	Recipients          []Recipient       `json:"recipients"`
	Retention           string            `json:"retention,omitempty"`
}

// Disclosure is everything the privacy policy discloses. Categories, Sensitive, Sold and Shared
// are PI categories across every declared column, sorted.
type Disclosure struct {
	Business   Business          `json:"business"`
	Categories []ccpa.PICategory `json:"categories"`
	Sensitive  []ccpa.PICategory `json:"sensitive"`
	Sold       []ccpa.PICategory `json:"sold"`
	Shared     []ccpa.PICategory `json:"shared"`
	Activities []Purpose         `json:"activities"`
	// UpdatedAt is the latest change of a purpose (zero without purposes).
	UpdatedAt time.Time `json:"-"`
}

func list[T any](j *db.JSON[[]T]) []T {
	if j == nil || j.V == nil {
		return []T{}
	}
	return j.V
}

func sensitive(row map[string]string) bool { return row["category"] == string(ccpa.Sensitive) }
func sold(row map[string]string) bool      { return row["sold"] == "true" }
func shared(row map[string]string) bool    { return row["shared"] == "true" }

// categories returns the PI categories of the rows keep accepts, sorted, without duplicates.
func categories(rows []map[string]string, keep func(map[string]string) bool) []ccpa.PICategory {
	out := []ccpa.PICategory{}
	for _, row := range rows {
		if c := ccpa.PICategory(row["pi_category"]); c != "" && keep(row) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out
}

func all(map[string]string) bool { return true }

// Export returns everything the privacy policy discloses, the purposes by name.
func (p *Package) Export(ctx context.Context) (Disclosure, error) {
	activities, err := model.Query[ProcessingActivity]().OrderBy("name").Get(ctx)
	if err != nil {
		return Disclosure{}, err
	}
	inventory := privacy.From(ctx).Inventory()
	d := Disclosure{Business: p.config.Business, Categories: categories(inventory, all),
		Sensitive: categories(inventory, sensitive), Sold: categories(inventory, sold),
		Shared: categories(inventory, shared), Activities: []Purpose{}}
	for _, a := range activities {
		if a.UpdatedAt.After(d.UpdatedAt) {
			d.UpdatedAt = a.UpdatedAt
		}
		var rows []map[string]string
		for _, m := range list(a.Models) {
			for _, row := range inventory {
				if row["model"] == m {
					rows = append(rows, row)
				}
			}
		}
		columns := []Column{}
		for _, row := range rows {
			columns = append(columns, Column{Table: row["table"], Column: row["column"], PICategory: ccpa.PICategory(row["pi_category"]),
				Sensitive: sensitive(row), Sold: sold(row), Shared: shared(row), Retention: row["retention"]})
		}
		purpose := Purpose{Name: a.Name, Purpose: a.Purpose, Consumers: list(a.Consumers), Categories: categories(rows, all),
			DataCategories: list(a.DataCategories), PersonalInformation: columns, Sources: list(a.Sources),
			Recipients: list(a.Recipients)}
		if a.Retention != nil {
			purpose.Retention = *a.Retention
		}
		d.Activities = append(d.Activities, purpose)
	}
	return d, nil
}

// CollectsSensitive reports sensitive personal information: post a "Limit the Use of My
// Sensitive Personal Information" link (§1798.135(a)(2)).
func CollectsSensitive(ctx context.Context) bool {
	return slices.ContainsFunc(privacy.From(ctx).Inventory(), sensitive)
}

// SellsOrShares reports personal information sold or shared: post a "Do Not Sell or Share My
// Personal Information" link (§1798.135(a)(1)).
func SellsOrShares(ctx context.Context) bool {
	return slices.ContainsFunc(privacy.From(ctx).Inventory(), func(row map[string]string) bool { return sold(row) || shared(row) })
}

func joined[T ~string](values []T, empty string) string {
	if len(values) == 0 {
		return empty
	}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = string(v)
	}
	return strings.Join(parts, ", ")
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// NoticesCommand is ccpa:notices [--json].
type NoticesCommand struct{ json bool }

func (*NoticesCommand) Name() string { return "ccpa:notices" }
func (*NoticesCommand) Description() string {
	return "Show what your CCPA privacy policy and notice at collection disclose"
}
func (c *NoticesCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.json, "json", false, "Print everything the privacy policy discloses, as JSON")
}
func (c *NoticesCommand) Run(ctx context.Context, out *console.Console) error {
	d, err := From(ctx).Export(ctx)
	if err != nil {
		return err
	}
	if c.json {
		b, err := json.MarshalIndent(d, "", "  ")
		if err != nil {
			return err
		}
		out.Line(string(b))
		return nil
	}
	out.Line("Activity | Purpose | Categories | Recipients | Retention")
	for _, a := range d.Activities {
		var cats []string
		for _, c := range a.Categories {
			cats = append(cats, string(c))
		}
		cats = append(cats, a.DataCategories...)
		var recipients []string
		for _, r := range a.Recipients {
			recipients = append(recipients, r.Name)
		}
		out.Linef("%s | %s | %s | %s | %s", a.Name, a.Purpose, joined(cats, "-"), joined(recipients, "-"), dash(a.Retention))
	}
	out.Linef("Sold: %s. Shared: %s. Sensitive: %s.", joined(d.Sold, "none"), joined(d.Shared, "none"), joined(d.Sensitive, "none"))
	if SellsOrShares(ctx) {
		out.Line(`You sell or share personal information: post a "Do Not Sell or Share My Personal Information" link.`)
	}
	if CollectsSensitive(ctx) {
		out.Line(`You collect sensitive personal information: post a "Limit the Use of My Sensitive Personal Information" link, unless you only use it for the purposes of Regulations §7027(m).`)
	}
	return nil
}

// Migrations creates ccpa_processing_activities; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_07_200300_create_ccpa_processing_activities_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "ccpa_processing_activities", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Text("purpose")
		t.JSON("consumers").Nullable()
		t.JSON("data_categories").Nullable()
		// Privacy models used for this purpose: their declared columns join in.
		t.JSON("models").Nullable()
		t.JSON("sources").Nullable()
		t.JSON("recipients").Nullable()
		t.String("retention").Nullable()
		t.Timestamps()
	})
}}}
