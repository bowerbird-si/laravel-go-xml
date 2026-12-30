# laravel-go-xml

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-xml/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-xml/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-xml) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-xml/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2022%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND BSD-3-Clause](https://img.shields.io/badge/licence-MIT%20AND%20BSD--3--Clause-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`sabre/xml`](https://github.com/sabre-io/xml): read and write XML with Clark names, ordered attributes and typed element mappings.

**Status** Alpha for Laravel 0.7. The core works without the framework.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-xml
```

```go
package xml_test

import (
	"fmt"
	"github.com/bowerbird-si/laravel-go-xml"
)

func Example() {
	service := xml.NewService()
	value, err := service.Expect(`<title xmlns="urn:book">Field notes</title>`, "{urn:book}title")
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output: Field notes
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [sabre/xml](https://github.com/sabre-io/xml) 4.1.3 (commit `34b902f3b26a`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 27 | 20 | 7 | 0 | 22 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-xml/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Use explicit limits and a fixed set of encodings. DTDs and arbitrary libxml flags are disabled.
- Native errors preserve stream failures and report limits instead of exposing libxml error arrays.
- Detached fragments restore inherited bindings. Nested markup keeps its original spelling instead of libxml normalization.
- Explicit field lists and typed constructors replace PHP property reflection.
- The caller supplies parameter names and order explicitly.
- URI resolution uses the native URL library, which can normalize escapes and host names differently.
- Go maps are sorted. Use ordered pairs or elements to preserve PHP insertion order.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-xml/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-xml` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
17 tests · 22 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-xml`](https://github.com/bowerbird-si/laravel-rust-xml): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [sabre/xml](https://github.com/sabre-io/xml). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND BSD-3-Clause`. See the [MIT licence](LICENSE). See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for third-party licences.
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
