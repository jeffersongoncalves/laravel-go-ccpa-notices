![Laravel Go CCPA Notices](banners/laravel-go-ccpa-notices.png)

# Laravel Go CCPA Notices

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-ccpa-notices?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ccpa-notices/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-ccpa-notices/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ccpa-notices/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-ccpa-notices?style=flat-square)](LICENSE.md)

CCPA/CPRA notices for [Laravel for Go](https://go.laravel.com): register each business or commercial purpose with the [laravel-go-ccpa](https://github.com/jeffersongoncalves/laravel-go-ccpa) models it uses, and get everything the privacy policy must disclose (Cal. Civ. Code §1798.130(a)(5); CCPA Regulations §7011): the categories collected, sensitive, sold and shared, per purpose with sources, recipients and retention. `PrivacyPolicy`, `NoticeAtCollection` and `OptOutLinks` render them in English or Spanish; `ccpa:notices` prints them and warns which links you must post.

Go port of [jeffersongoncalves/laravel-ccpa-notices](https://github.com/jeffersongoncalves/laravel-ccpa-notices).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-ccpa-notices
```

```go
import "github.com/jeffersongoncalves/laravel-go-ccpa-notices"

laravel.Options{
	Packages: []laravel.Package{
		ccpa.New(func(cfg *privacy.Config) { cfg.Models = models }), // the declared columns
		ccpanotices.New(), // ccpa_processing_activities migration + ccpa:notices
	},
}
```

| Env | Default | |
|---|---|---|
| `CCPA_BUSINESS_NAME` | `APP_NAME` | The business, as the policy names it |
| `CCPA_BUSINESS_CONTACT` | | Shown with the ways to make a request |
| `CCPA_TOLL_FREE_NUMBER` | | Required unless you only operate online with a direct relationship (§1798.130(a)(1)) |

## Usage

```go
notices := ccpanotices.From(r)

notices.Add(r, ccpanotices.Activity{
	Name: "Orders", Purpose: "Deliver purchases",
	Models:     []string{"Customer"},          // their declared columns join in
	Sources:    []string{"Directly from you"},
	Recipients: []ccpanotices.Recipient{{Name: "ShipFast", Role: "service_provider"}},
	Retention:  "7 years",
})

notices.Export(r)                     // categories, sensitive, sold, shared, purposes
ccpanotices.SellsOrShares(r)          // post "Do Not Sell or Share" (§1798.135(a)(1))
ccpanotices.CollectsSensitive(r)      // post "Limit the Use" (§1798.135(a)(2))

links := ccpanotices.Links{Requests: "/privacy/requests", OptOut: "/do-not-sell", Limit: "/limit", Policy: "/privacy"}
notices.PrivacyPolicy(r, ccpanotices.En, links)       // <article class="ccpa-privacy-policy">
notices.NoticeAtCollection(r, ccpanotices.Es, links)  // <aside class="ccpa-notice-at-collection">
ccpanotices.OptOutLinks(r, ccpanotices.En, links)     // only the links that apply
```

```bash
your-app ccpa:notices [--json]
```

Errors come back as `error` (query errors). Differences from the PHP package: the notices are HTML strings instead of Blade components, and there is no facade.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
