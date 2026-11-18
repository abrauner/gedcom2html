package render

import (
	"crypto/sha256"
	"encoding/base64"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// i18nKeys returns the keys of the UI string table for lang in the page
// template, nested keys (date qualifiers) included.
func i18nKeys(t *testing.T, lang string) []string {
	t.Helper()
	m := regexp.MustCompile(`(?s)\n  ` + lang + `: \{\n(.*?)\n  \}`).FindStringSubmatch(pageTemplate)
	if m == nil {
		t.Fatalf("no %s table in template.html", lang)
	}
	var keys []string
	for _, k := range regexp.MustCompile(`([A-Za-z]+):`).FindAllStringSubmatch(m[1], -1) {
		keys = append(keys, k[1])
	}
	sort.Strings(keys)
	return keys
}

func TestTemplateLanguagesComplete(t *testing.T) {
	en, de := i18nKeys(t, "en"), i18nKeys(t, "de")
	if len(en) < 40 {
		t.Fatalf("only %d keys found in the en table; did the template layout change?", len(en))
	}
	if !reflect.DeepEqual(en, de) {
		t.Errorf("en and de UI strings differ:\n en %v\n de %v", en, de)
	}
}

func TestTemplateIsSelfContained(t *testing.T) {
	// The page must work offline: no scripts, styles, fonts or images
	// from elsewhere. The SVG namespace is the only URL allowed.
	for _, u := range regexp.MustCompile(`(?i)(https?:)?//[a-z0-9.-]+\.[a-z]{2,}[^\s"')]*`).FindAllString(pageTemplate, -1) {
		if u != "http://www.w3.org/2000/svg" {
			t.Errorf("external reference in template.html: %s", u)
		}
	}
	for _, s := range []string{"@import", "<link", "<iframe", "fetch(", "XMLHttpRequest", "<script src"} {
		if strings.Contains(pageTemplate, s) {
			t.Errorf("template.html must not use %q", s)
		}
	}
}

func TestRenderFillsAllPlaceholders(t *testing.T) {
	page, _ := renderPage(t, sampleTree(t), Options{})
	if m := regexp.MustCompile(`\{\{[A-Z]+\}\}`).FindString(page); m != "" {
		t.Errorf("placeholder %s left in the page", m)
	}
}

// The page carries a Content-Security-Policy that allows no network access
// at all and only the page's own script, identified by its hash.
func TestRenderContentSecurityPolicy(t *testing.T) {
	page, _ := renderPage(t, sampleTree(t), Options{})
	csp := regexp.MustCompile(`<meta http-equiv="Content-Security-Policy" content="([^"]+)">`).FindStringSubmatch(page)
	if csp == nil {
		t.Fatal("no Content-Security-Policy in the page")
	}
	if !strings.Contains(page[:strings.Index(page, "<style>")], csp[0]) {
		t.Error("the policy must come before the first style or script")
	}
	scripts := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(page, -1)
	if len(scripts) != 1 {
		t.Fatalf("want exactly one executable script, found %d", len(scripts))
	}
	sum := sha256.Sum256([]byte(scripts[0][1]))
	want := "default-src 'none'; script-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) +
		"'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'"
	if csp[1] != want {
		t.Errorf("policy\n got %s\nwant %s", csp[1], want)
	}
}
