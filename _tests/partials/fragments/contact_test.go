package fragments

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContactFragmentStandardNetlifyRecaptchaCustomAndHiddenFields(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\nbackground = \"primary\"\n" +
			"title = \"CONTACT_US\"\nform_name = \"custom-contact\"\npost_url = \"/submit\"\nbutton_text = \"SEND_NOW\"\n" +
			"[message]\n  success = \"Custom **OK**\"\n  error = \"Custom **ERR**\"\n" +
			"[fields.name]\n  text = \"Full Name\"\n  error = \"Name missing\"\n" +
			"[fields.email]\n  text = \"Email Addr\"\n  error = \"Email invalid\"\n" +
			"[fields.phone]\n  text = \"Phone Num\"\n" +
			"[fields.message]\n  text = \"Your Msg\"\n" +
			"[[fields.custom]]\n  name = \"company\"\n  text = \"Company\"\n  validation = \"regex\"\n  validation_regex = \"^[A-Z]+$\"\n  required = true\n  error = \"Company invalid\"\n" +
			"[[fields.hidden]]\n  name = \"source\"\n  value = \"test\"\n" +
			"[[fields.hidden]]\n  name = \"site\"\n" +
			"[[fields.hidden]]\n  name = \"page\"\n+++\n",
		"content/_index/contact_netlify.md": "+++\nfragment = \"contact\"\nweight = 12\nnetlify = true\ntitle = \"NETLIFY_CONTACT\"\n+++\n",
		"content/_index/contact_recaptcha.md": "+++\nfragment = \"contact\"\nweight = 14\ntitle = \"CAPTCHA_CONTACT\"\n" +
			"post_url = \"/captcha-submit\"\n[recaptcha]\n  sitekey = \"test-site-key\"\n+++\n",
		"content/_index/contact_custom_phone.md": "+++\nfragment = \"contact\"\nweight = 16\ntitle = \"CUSTOM_PHONE\"\n" +
			"post_url = \"/custom-phone\"\n" +
			"[[fields.custom]]\n  name = \"phone\"\n  text = \"Custom Phone\"\n  error = \"Phone bad\"\n" +
			"[[fields.custom]]\n  name = \"department\"\n  text = \"Department\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "contact/index.html")
	dom := testkit.ParseHTML(html)

	// Standard form on primary bg -> btn-dark
	contact := dom.FindOne(testkit.Query{Tag: "section", ID: "contact"})
	form := contact.FindOne(testkit.Query{Tag: "form", ID: "custom-contact"})
	if form == nil || form.Attr("action") != "/submit" {
		t.Fatal("missing or invalid #custom-contact form")
	}
	inputs := make(map[string]*testkit.HTMLNode)
	for _, inp := range form.FindAll(testkit.Query{Tag: "input"}) {
		inputs[inp.Attr("name")] = inp
	}
	if inputs["name"].Attr("data-validation-error-msg") != "Name missing" ||
		inputs["email"].Attr("data-validation-error-msg") != "Email invalid" ||
		inputs["phone"] == nil ||
		inputs["company"].Attr("data-validation") != "regex" ||
		inputs["company"].Attr("data-validation-regex") != "^[A-Z]+$" ||
		!inputs["company"].HasAttr("required") ||
		inputs["company"].Attr("data-validation-error-msg") != "Company invalid" ||
		inputs["source"].Attr("value") != "test" ||
		inputs["site"].Attr("value") != "https://example.test/" ||
		inputs["page"].Attr("value") != "/" {
		t.Fatal("unexpected contact form input attributes")
	}
	if form.FindOne(testkit.Query{Tag: "textarea"}) == nil {
		t.Fatal("missing contact textarea")
	}
	submitBtn := form.FindOne(testkit.Query{Tag: "button", Class: "submit-btn"})
	if submitBtn == nil || !submitBtn.HasClass("btn-dark") || strings.TrimSpace(submitBtn.Text()) != "SEND_NOW" {
		t.Fatal("unexpected contact submit button")
	}
	if !strings.Contains(form.FindOne(testkit.Query{Tag: "div", ID: "generic-success"}).FindOne(testkit.Query{Tag: "strong"}).Text(), "OK") ||
		!strings.Contains(form.FindOne(testkit.Query{Tag: "div", ID: "generic-error"}).FindOne(testkit.Query{Tag: "strong"}).Text(), "ERR") {
		t.Fatal("unexpected contact success/error messages")
	}

	// Netlify form
	netlifyForm := dom.FindOne(testkit.Query{Tag: "section", ID: "contact_netlify"}).FindOne(testkit.Query{Tag: "form"})
	if netlifyForm.Attr("data-has-netlify") != "true" || !netlifyForm.HasAttr("netlify") || netlifyForm.HasAttr("action") ||
		netlifyForm.FindOne(testkit.Query{Tag: "div", HasAttrs: []string{"netlify-recaptcha"}}) == nil {
		t.Fatal("unexpected Netlify contact form")
	}

	// reCAPTCHA form + scripts
	capBtn := dom.FindOne(testkit.Query{Tag: "section", ID: "contact_recaptcha"}).FindOne(testkit.Query{Tag: "button", Class: "g-recaptcha"})
	if capBtn == nil || capBtn.Attr("data-sitekey") != "test-site-key" ||
		capBtn.Attr("data-callback") != "onContactCaptcha" || !capBtn.HasAttr("disabled") {
		t.Fatal("unexpected reCAPTCHA button")
	}
	var scripts []string
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		scripts = append(scripts, s.Attr("src"))
	}
	if !slices.Contains(scripts, "https://www.google.com/recaptcha/api.js") {
		t.Fatalf("missing Google recaptcha script in %v", scripts)
	}
	hasContactJS := false
	for _, s := range scripts {
		if strings.Contains(s, "syna-contact") {
			hasContactJS = true
			break
		}
	}
	if !hasContactJS {
		t.Fatal("missing syna-contact script")
	}

	// Custom phone field regex validation
	customPhoneForm := dom.FindOne(testkit.Query{Tag: "section", ID: "contact_custom_phone"}).FindOne(testkit.Query{Tag: "form"})
	customPhoneInput := customPhoneForm.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "phone"}})
	if customPhoneInput == nil ||
		customPhoneInput.Attr("data-validation") != "regex" ||
		customPhoneInput.Attr("data-validation-regex") != "^([0-9,\\+]+)$" {
		t.Fatalf("unexpected custom phone attributes: %+v", customPhoneInput)
	}
	deptInput := customPhoneForm.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "department"}})
	if deptInput == nil ||
		deptInput.Attr("data-validation-error-msg") != "Please fill the field" ||
		strings.Contains(html, "%!(EXTRA") {
		t.Fatalf("unexpected custom fallback error msg: %+v", deptInput)
	}

	// Escaping author-controlled quotes in post_url and validation_regex
	escPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/esc.md": "+++\nfragment = \"contact\"\nweight = 10\n" +
			"post_url = '/submit\" onclick=\"alert(1)'\n" +
			"[[fields.custom]]\n  name = \"code\"\n  validation = \"regex\"\n  validation_regex = \"^[a'b\\\"]$\"\n+++\n",
	})
	escHTML := testkit.ReadPublicFile(t, escPub, "index.html")
	testkit.AssertBalancedHTML(t, escHTML, "contact/esc.html")
	if strings.Contains(escHTML, `onclick="alert(1)"`) {
		t.Fatalf("unescaped attribute breakout in contact form:\n%s", escHTML)
	}
}
