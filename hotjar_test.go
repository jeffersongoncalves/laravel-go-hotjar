package hotjar_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	hotjar "github.com/jeffersongoncalves/laravel-go-hotjar"
)

func TestRendersTheSnippetWithSiteAndVersion(t *testing.T) {
	s := hotjar.Settings{}.Defaults()
	s.SiteID = new("1234567")
	html := string(hotjar.Script(s, "n"))
	if !strings.HasPrefix(html, `<script nonce="n">`) || !strings.Contains(html, "h._hjSettings={hjid:1234567,hjsv:6};") {
		t.Fatal(html)
	}
}

func TestRendersNothingWithoutASiteID(t *testing.T) {
	if html := string(hotjar.Script(hotjar.Settings{}.Defaults(), "")); html != "" {
		t.Fatal(html)
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := hotjar.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, hotjar.Settings{SiteID: new("1234567"), Version: 6}); err != nil {
		t.Fatal(err)
	}
	html, err = hotjar.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
