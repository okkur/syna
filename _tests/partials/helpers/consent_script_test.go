package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConsentScriptHelperModes(t *testing.T) {
	t.Parallel()

	tmpl := `{{- define "main" -}}
{{- $m := partial "helpers/consent-manifest.html" (dict "root" .) -}}
{{- if eq .Params.case "inline" -}}
  {{- partial "helpers/consent-script.html" (dict "manifest" $m "category" "analytics" "service" "google-analytics" "scope" "global" "inline" "window.dataLayer=[];") -}}
{{- else if eq .Params.case "ungated" -}}
  {{- partial "helpers/consent-script.html" (dict "manifest" $m "gated" false "src" "https://example.test/ok.js" "async" true) -}}
{{- else -}}
  {{- partial "helpers/consent-script.html" (dict "manifest" $m "category" (.Params.cat | default "analytics") "service" (.Params.svc | default "google-analytics") "scope" (.Params.scope | default "global") "src" "https://www.googletagmanager.com/gtag/js?id=G-1" "async" true "defer" true "integrity" "sha384-abc" "crossorigin" "anonymous" "name" "ga-ext") -}}
{{- end -}}
{{- end -}}`

	files := map[string]string{
		"layouts/_default/single.html": tmpl,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/ext.md":               "+++\ntitle = \"Ext\"\n+++\n",
		"content/inline.md":            "+++\ntitle = \"Inline\"\ncase = \"inline\"\n+++\n",
		"content/ungated.md":           "+++\ntitle = \"Ungated\"\ncase = \"ungated\"\n+++\n",
		"content/matomo.md":            "+++\ntitle = \"Matomo\"\nsvc = \"matomo\"\n+++\n",
		"content/unmapped.md":          "+++\ntitle = \"Unmapped\"\nsvc = \"unmapped-svc\"\n+++\n",
	}

	// 1. Builtin mode
	pubBuiltin := testkit.BuildSite(t, files)
	extHTML := testkit.ReadPublicFile(t, pubBuiltin, "ext/index.html")
	testkit.AssertNoBadArtifacts(t, extHTML, "builtin/ext")
	extScript := testkit.MustFindOne(t, testkit.ParseHTML(extHTML), testkit.Query{Tag: "script"}, "builtin ext <script>")
	if extScript.HasAttr("src") {
		t.Fatalf("builtin mode must NOT emit src attribute, got %+v", extScript.Attrs)
	}
	for k, want := range map[string]string{
		"type":                     "text/plain",
		"data-consent-category":    "analytics",
		"data-consent-service":     "google-analytics",
		"data-consent-scope":       "global",
		"data-consent-src":         "https://www.googletagmanager.com/gtag/js?id=G-1",
		"data-consent-async":       "true",
		"data-consent-defer":       "true",
		"data-consent-integrity":   "sha384-abc",
		"data-consent-crossorigin": "anonymous",
		"data-consent-name":        "ga-ext",
	} {
		if extScript.Attr(k) != want {
			t.Errorf("builtin attr %q: got %q, want %q", k, extScript.Attr(k), want)
		}
	}

	inlineHTML := testkit.ReadPublicFile(t, pubBuiltin, "inline/index.html")
	inlineScript := testkit.MustFindOne(t, testkit.ParseHTML(inlineHTML), testkit.Query{Tag: "script"}, "builtin inline <script>")
	if inlineScript.Attr("type") != "text/plain" || !strings.Contains(inlineScript.Text(), "window.dataLayer=[];") {
		t.Fatalf("unexpected builtin inline script: attrs=%+v text=%q", inlineScript.Attrs, inlineScript.Text())
	}

	ungatedHTML := testkit.ReadPublicFile(t, pubBuiltin, "ungated/index.html")
	ungatedScript := testkit.MustFindOne(t, testkit.ParseHTML(ungatedHTML), testkit.Query{Tag: "script"}, "ungated <script>")
	if ungatedScript.HasAttr("type") || ungatedScript.Attr("src") != "https://example.test/ok.js" || !ungatedScript.HasAttr("async") {
		t.Fatalf("unexpected ungated script: attrs=%+v", ungatedScript.Attrs)
	}

	// 2. Custom CMP: Usercentrics (service mode, src)
	pubUC := testkit.BuildSite(t, files, testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
  [params.privacy.external]
    script_type = "text/plain"
    script_attr = "data-usercentrics"
    src_attr = "src"
    value_mode = "service"
    [params.privacy.external.value_map]
      google-analytics = "Google Analytics"
`))
	ucScript := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pubUC, "ext/index.html")), testkit.Query{Tag: "script"}, "usercentrics <script>")
	if ucScript.Attr("type") != "text/plain" || ucScript.Attr("data-usercentrics") != "Google Analytics" || ucScript.Attr("src") != "https://www.googletagmanager.com/gtag/js?id=G-1" {
		t.Fatalf("unexpected usercentrics script: %+v", ucScript.Attrs)
	}
	// Fallback to raw service ID when key is missing from value_map.
	ucUnmapped := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pubUC, "unmapped/index.html")), testkit.Query{Tag: "script"}, "usercentrics unmapped")
	if ucUnmapped.Attr("data-usercentrics") != "unmapped-svc" {
		t.Fatalf("expected fallback service ID, got %+v", ucUnmapped.Attrs)
	}

	// 3. Custom CMP: Cookiebot (category mode, src)
	pubCB := testkit.BuildSite(t, files, testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
  [params.privacy.external]
    script_attr = "data-cookieconsent"
    value_mode = "category"
    [params.privacy.external.value_map]
      analytics = "statistics"
`))
	cbScript := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pubCB, "ext/index.html")), testkit.Query{Tag: "script"}, "cookiebot <script>")
	if cbScript.Attr("data-cookieconsent") != "statistics" || cbScript.Attr("src") != "https://www.googletagmanager.com/gtag/js?id=G-1" {
		t.Fatalf("unexpected cookiebot script: %+v", cbScript.Attrs)
	}

	// 4. Custom CMP: Klaro (service mode, data-src)
	pubKlaro := testkit.BuildSite(t, files, testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
  [params.privacy.external]
    script_attr = "data-name"
    src_attr = "data-src"
    value_mode = "service"
    [params.privacy.external.value_map]
      matomo = "matomo"
`))
	klaroScript := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pubKlaro, "matomo/index.html")), testkit.Query{Tag: "script"}, "klaro <script>")
	if klaroScript.HasAttr("src") || klaroScript.Attr("data-name") != "matomo" || klaroScript.Attr("data-src") != "https://www.googletagmanager.com/gtag/js?id=G-1" {
		t.Fatalf("unexpected klaro script: %+v", klaroScript.Attrs)
	}

	// 5. Invalid script_attr safely omitted
	pubBadAttr := testkit.BuildSite(t, files, testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
  [params.privacy.external]
    script_attr = "bad attr!"
`))
	badHTML := testkit.ReadPublicFile(t, pubBadAttr, "ext/index.html")
	testkit.AssertNoBadArtifacts(t, badHTML, "custom/bad-attr")
	badScript := testkit.MustFindOne(t, testkit.ParseHTML(badHTML), testkit.Query{Tag: "script"}, "bad-attr <script>")
	if badScript.Attr("type") != "text/plain" || badScript.HasAttr("bad") {
		t.Fatalf("expected invalid script_attr omitted, got %+v", badScript.Attrs)
	}

	// 6. provider = "off" emits standard script tag
	pubOff := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"off\"\n"))
	offScript := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pubOff, "ext/index.html")), testkit.Query{Tag: "script"}, "off <script>")
	if offScript.HasAttr("type") || offScript.Attr("src") != "https://www.googletagmanager.com/gtag/js?id=G-1" || !offScript.HasAttr("async") || !offScript.HasAttr("defer") {
		t.Fatalf("unexpected off script: %+v", offScript.Attrs)
	}

	// 7. Extra attributes, type, and id forwarding across ungated/off, builtin, and custom branches.
	extraTmpl := `{{- define "main" -}}
{{- $m := partial "helpers/consent-manifest.html" (dict "root" .) -}}
{{- $extra := slice (dict "name" "data-domain" "value" "example.org" "has_value" true) (dict "name" "nomodule" "value" "" "has_value" false) (dict "name" "data-consent-evil" "value" "skip" "has_value" true) (dict "name" "data-name" "value" "collide" "has_value" true) -}}
{{- partial "helpers/consent-script.html" (dict "manifest" $m "category" "analytics" "service" "plausible" "scope" "global" "src" "https://plausible.io/js/script.js" "defer" true "type" "module" "id" "plausible-id" "extra_attrs" $extra) -}}
{{- end -}}`
	extraFiles := map[string]string{
		"layouts/_default/single.html": extraTmpl,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/page.md":              "+++\ntitle = \"Page\"\n+++\n",
	}
	bS := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, testkit.BuildSite(t, extraFiles), "page/index.html")), testkit.Query{Tag: "script"}, "extra builtin")
	if bS.Attr("data-consent-type") != "module" || bS.Attr("data-consent-id") != "plausible-id" || bS.HasAttr("id") ||
		bS.Attr("data-domain") != "example.org" || !bS.HasAttr("nomodule") || bS.HasAttr("data-consent-evil") {
		t.Fatalf("unexpected extra builtin attrs: %+v", bS.Attrs)
	}
	cS := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, testkit.BuildSite(t, extraFiles, testkit.WithExtraConfig(`
[params.privacy]
  provider = "custom"
[params.privacy.external]
  script_attr = "data-name"
`)), "page/index.html")), testkit.Query{Tag: "script"}, "extra custom")
	if cS.Attr("id") != "plausible-id" || cS.Attr("data-orig-type") != "module" ||
		cS.Attr("data-domain") != "example.org" || !cS.HasAttr("nomodule") ||
		cS.Attr("data-name") != "plausible" || cS.HasAttr("data-consent-evil") {
		t.Fatalf("unexpected extra custom attrs: %+v", cS.Attrs)
	}
	oS := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, testkit.BuildSite(t, extraFiles, testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"off\"\n")), "page/index.html")), testkit.Query{Tag: "script"}, "extra off")
	if oS.Attr("type") != "module" || oS.Attr("id") != "plausible-id" ||
		oS.Attr("data-domain") != "example.org" || !oS.HasAttr("nomodule") || oS.HasAttr("data-consent-evil") {
		t.Fatalf("unexpected extra off attrs: %+v", oS.Attrs)
	}
}
