// Package hotjar renders the Hotjar tracking script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same hotjar group as the PHP package.
// [Render] returns the HTML for your layout.
package hotjar

import (
	"context"
	"html/template"
	"strconv"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the hotjar settings group.
type Settings struct {
	// SiteID is the Hotjar site ID. Empty = no script.
	SiteID *string `json:"site_id"`
	// Version is the snippet version (hjsv).
	Version int64 `json:"version"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "hotjar" }

// Defaults are the values of properties without a row (the PHP settings migration's).
func (Settings) Defaults() Settings { return Settings{Version: 6} }

// Script returns the Hotjar snippet, or "" without a site ID.
func Script(s Settings, nonce string) template.HTML {
	site := deref(s.SiteID)
	if site == "" {
		return ""
	}
	return template.HTML(`<script` + nonceAttribute(nonce) + `>
    (function(h,o,t,j,a,r){
        h.hj=h.hj||function(){(h.hj.q=h.hj.q||[]).push(arguments)};
        h._hjSettings={hjid:` + e(site) + `,hjsv:` + strconv.FormatInt(s.Version, 10) + `};
        a=o.getElementsByTagName('head')[0];
        r=o.createElement('script');r.async=1;
        r.src=t+h._hjSettings.hjid+j+h._hjSettings.hjsv;
        a.appendChild(r);
    })(window,document,'https://static.hotjar.com/c/hotjar-','.js?sv=');
</script>`)
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
