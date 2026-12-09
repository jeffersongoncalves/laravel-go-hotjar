![Laravel Go Hotjar](banners/laravel-go-hotjar.png)

# Laravel Go Hotjar

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-hotjar?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-hotjar/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-hotjar/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-hotjar/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-hotjar?style=flat-square)](LICENSE.md)

[Hotjar tracking script](https://www.hotjar.com) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-hotjar](https://github.com/jeffersongoncalves/laravel-hotjar). The settings live in the same `settings` rows (group `hotjar`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-hotjar
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import hotjar "github.com/jeffersongoncalves/laravel-go-hotjar"

s := hotjar.Settings{}.Defaults()
s.SiteID = new("1234567")
err := settings.Save(ctx, s)

// in your layout's <head>; "" without a site ID
html, err := hotjar.Render(r)
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `hotjar.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `site_id` | `nil` | Hotjar site ID. Empty renders nothing. |
| `version` | `6` | Snippet version (`hjsv`). |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
