package ccpanotices_test

import (
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-ccpa"
	"github.com/jeffersongoncalves/laravel-go-ccpa-notices"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestDisclosesCategoriesPurposesAndLinks(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			ccpa.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					ccpa.Describe(privacy.Field{Column: "email"}, ccpa.Details{PICategory: ccpa.Identifiers, Shared: true}),
					ccpa.Describe(privacy.Field{Column: "location"}, ccpa.Details{Category: ccpa.Sensitive, PICategory: ccpa.Geolocation}),
				}}}
			}),
			ccpanotices.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":               "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"CCPA_BUSINESS_NAME":    "Acme & Co",
		"CCPA_TOLL_FREE_NUMBER": "1-800-555-0100",
		"DATABASE_URL":          "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	notices := ccpanotices.From(ctx)

	if got := ccpanotices.OptOutLinks(ctx, ccpanotices.En, ccpanotices.Links{}); got != "" {
		t.Errorf("no URLs = %q", got)
	}

	must(notices.Add(ctx, ccpanotices.Activity{
		Name: "Orders", Purpose: "Deliver purchases", Models: []string{"Customer"},
		Sources:    []string{"Directly from you"},
		Recipients: []ccpanotices.Recipient{{Name: "ShipFast", Role: "service_provider"}},
		Retention:  "7 years",
	}))

	d := must(notices.Export(ctx))
	if d.Business.Name != "Acme & Co" || !slices.Equal(d.Categories, []ccpa.PICategory{ccpa.Geolocation, ccpa.Identifiers}) ||
		!slices.Equal(d.Sensitive, []ccpa.PICategory{ccpa.Geolocation}) || !slices.Equal(d.Shared, []ccpa.PICategory{ccpa.Identifiers}) ||
		len(d.Sold) != 0 || !d.Activities[0].PersonalInformation[1].Sensitive {
		t.Errorf("export = %+v", d)
	}
	if !ccpanotices.SellsOrShares(ctx) || !ccpanotices.CollectsSensitive(ctx) {
		t.Error("sells or shares, collects sensitive")
	}
	client.Command("ccpa:notices").AssertSuccessful().
		AssertOutputContains("Orders | Deliver purchases | geolocation, identifiers | ShipFast | 7 years").
		AssertOutputContains("Sold: none. Shared: identifiers. Sensitive: geolocation.").
		AssertOutputContains(`post a "Do Not Sell or Share My Personal Information" link`)
	client.Command("ccpa:notices --json").AssertSuccessful().AssertOutputContains(`"toll_free_number": "1-800-555-0100"`)

	links := ccpanotices.Links{Requests: "/privacy/requests", OptOut: "/do-not-sell", Limit: "/limit", Policy: "/privacy"}
	policy := must(notices.PrivacyPolicy(ctx, ccpanotices.En, links))
	for _, want := range []string{
		"Acme &amp; Co collects", "Geolocation data, Identifiers", "ShipFast (service provider)",
		"for cross-context behavioral advertising: Identifiers", "1-800-555-0100", `href="/do-not-sell"`, `href="/privacy/requests"`,
	} {
		if !strings.Contains(policy, want) {
			t.Errorf("policy misses %q", want)
		}
	}

	es := must(notices.NoticeAtCollection(ctx, ccpanotices.Es, links))
	for _, want := range []string{"Datos de geolocalización, Identificadores", "Deliver purchases", "Limitar el uso", `href="/privacy"`} {
		if !strings.Contains(es, want) {
			t.Errorf("notice misses %q", want)
		}
	}
}
