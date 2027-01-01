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
		"content/_index/contact_netlify_recaptcha.md": "+++\nfragment = \"contact\"\nweight = 18\ntitle = \"NETLIFY_AND_CAPTCHA\"\n" +
			"netlify = true\n[recaptcha]\n  sitekey = \"ignored-key\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "contact/index.html")
	dom := testkit.ParseHTML(html)

	// Standard form on default dark primary bg (#00838F) -> btn-light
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
		inputs["name"].Attr("placeholder") != "Full Name" ||
		inputs["email"].Attr("data-validation-error-msg") != "Email invalid" ||
		inputs["email"].Attr("placeholder") != "Email Addr" ||
		inputs["phone"] == nil ||
		inputs["phone"].Attr("placeholder") != "Phone Num" ||
		inputs["company"].Attr("data-validation") != "regex" ||
		inputs["company"].Attr("data-validation-regex") != "^[A-Z]+$" ||
		!inputs["company"].HasAttr("required") ||
		inputs["company"].Attr("data-validation-error-msg") != "Company invalid" ||
		inputs["company"].Attr("placeholder") != "Company" ||
		inputs["source"].Attr("value") != "test" ||
		inputs["site"].Attr("value") != "https://example.test/" ||
		inputs["page"].Attr("value") != "/" {
		t.Fatal("unexpected contact form input attributes")
	}
	textarea := form.FindOne(testkit.Query{Tag: "textarea"})
	if textarea == nil || textarea.Attr("placeholder") != "Your Msg" ||
		textarea.Attr("data-validation-error-msg") != "Please enter a message" {
		t.Fatalf("unexpected contact textarea: %+v", textarea)
	}
	for _, fieldID := range []string{"name-contact", "email-contact", "phone-contact", "message-contact"} {
		if form.FindOne(testkit.Query{ID: fieldID}) == nil {
			t.Fatalf("expected scoped contact control #%s", fieldID)
		}
	}
	for _, errID := range []string{"name-error-contact", "email-error-contact", "phone-error-contact", "message-error-contact"} {
		errEl := form.FindOne(testkit.Query{Tag: "div", ID: errID})
		if errEl == nil || errEl.HasClass("d-none") {
			t.Fatalf("expected visible error slot #%s without d-none", errID)
		}
	}
	submitBtn := form.FindOne(testkit.Query{Tag: "button", Class: "submit-btn"})
	if submitBtn == nil || !submitBtn.HasClass("btn-light") || strings.TrimSpace(submitBtn.Text()) != "SEND_NOW" {
		t.Fatal("unexpected contact submit button")
	}
	if !strings.Contains(form.FindOne(testkit.Query{Tag: "div", ID: "generic-success-contact"}).FindOne(testkit.Query{Tag: "strong"}).Text(), "OK") ||
		!strings.Contains(form.FindOne(testkit.Query{Tag: "div", ID: "generic-error-contact"}).FindOne(testkit.Query{Tag: "strong"}).Text(), "ERR") {
		t.Fatal("unexpected contact success/error messages")
	}

	// Netlify form
	netlifyForm := dom.FindOne(testkit.Query{Tag: "section", ID: "contact_netlify"}).FindOne(testkit.Query{Tag: "form"})
	if netlifyForm.Attr("data-has-netlify") != "true" || !netlifyForm.HasAttr("netlify") || netlifyForm.HasAttr("action") ||
		netlifyForm.FindOne(testkit.Query{Tag: "div", HasAttrs: []string{"netlify-recaptcha"}}) == nil {
		t.Fatal("unexpected Netlify contact form")
	}

	// reCAPTCHA form (gated behind inline facade by default) + scripts + filler/error slots + netlify+recaptcha mutual exclusion
	capSec := dom.FindOne(testkit.Query{Tag: "section", ID: "contact_recaptcha"})
	capFacade := testkit.MustFindOne(t, capSec, testkit.Query{Attrs: map[string]string{"data-consent-service": "recaptcha"}}, "recaptcha facade")
	if !capFacade.HasAttr("data-consent-facade") || capFacade.Attr("data-consent-scripts") != "recaptcha" {
		t.Fatalf("unexpected recaptcha facade: %+v", capFacade.Attrs)
	}
	capTpl := testkit.MustFindOne(t, capFacade, testkit.Query{Tag: "template", HasAttrs: []string{"data-consent-template"}}, "recaptcha template")
	capBtn := capTpl.FindOne(testkit.Query{Tag: "button", Class: "g-recaptcha"})
	if capBtn == nil || capBtn.Attr("data-sitekey") != "test-site-key" ||
		capBtn.Attr("data-callback") != "onContactCaptcha" || !capBtn.HasAttr("disabled") {
		t.Fatal("unexpected reCAPTCHA button")
	}
	if capErr := capSec.FindOne(testkit.Query{Tag: "div", Class: "captcha-error"}); capErr == nil || !capErr.HasClass("d-none") {
		t.Fatalf("expected .captcha-error.d-none on recaptcha form")
	}
	if capTpl.FindOne(testkit.Query{Tag: "span", Class: "g-recaptcha-filler"}) == nil {
		t.Fatalf("expected .g-recaptcha-filler on recaptcha form template")
	}

	netCapForm := dom.FindOne(testkit.Query{Tag: "section", ID: "contact_netlify_recaptcha"}).FindOne(testkit.Query{Tag: "form"})
	if netCapForm == nil || netCapForm.ID() != netCapForm.Attr("name") ||
		netCapForm.FindOne(testkit.Query{Tag: "div", HasAttrs: []string{"netlify-recaptcha"}}) == nil ||
		netCapForm.FindOne(testkit.Query{Tag: "button", Class: "submit-btn"}) == nil ||
		netCapForm.FindOne(testkit.Query{Tag: "div", Class: "g-recaptcha-container"}) != nil ||
		netCapForm.FindOne(testkit.Query{Tag: "button", Class: "g-recaptcha"}) != nil {
		t.Fatalf("netlify + recaptcha should render netlify-recaptcha without g-recaptcha-container")
	}
	var scripts []string
	var hasGatedRecaptcha bool
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("src") == "https://www.google.com/recaptcha/api.js?render=explicit" {
			t.Fatal("recaptcha script must not emit live src when gated")
		}
		if s.Attr("type") == "text/plain" && s.Attr("data-consent-src") == "https://www.google.com/recaptcha/api.js?render=explicit" && s.Attr("data-consent-service") == "recaptcha" {
			hasGatedRecaptcha = true
		}
		scripts = append(scripts, s.Attr("src"))
	}
	if !hasGatedRecaptcha {
		t.Fatalf("missing gated Google recaptcha script")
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
	escDOM := testkit.ParseHTML(escHTML)
	escForm := escDOM.FindOne(testkit.Query{Tag: "section", ID: "esc"}).FindOne(testkit.Query{Tag: "form"})
	if escForm == nil {
		t.Fatal("missing #esc form")
	}
	if escForm.Attr("action") != `/submit%22%20onclick=%22alert%281%29` {
		t.Fatalf("esc form action = %q, want %q", escForm.Attr("action"), `/submit%22%20onclick=%22alert%281%29`)
	}
	if escForm.HasAttr("onclick") {
		t.Fatalf("quote injection created onclick attribute on form: %+v", escForm.Attrs)
	}
	codeInput := escForm.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "code"}})
	if codeInput == nil || codeInput.Attr("data-validation-regex") != `^[a'b"]$` {
		t.Fatalf("unexpected code input validation regex: %+v", codeInput)
	}

	// Verify zero duplicate IDs across the 5 contact forms rendered on the main test page,
	// no <textarea type="text">, and <button type="button" data-action="return-form"> on every form.
	testkit.AssertUniqueIDs(t, dom, "contact/index.html")
	textareas := dom.FindAll(testkit.Query{Tag: "textarea"})
	if len(textareas) != 1 {
		t.Fatalf("expected 1 contact <textarea> element (only #contact configures fields.message), got %d", len(textareas))
	}
	for _, ta := range textareas {
		if ta.HasAttr("type") {
			t.Fatalf("textarea must not have invalid type attribute: %+v", ta.Attrs)
		}
	}
	returnBtns := dom.FindAll(testkit.Query{Tag: "button", Attrs: map[string]string{"data-action": "return-form"}})
	if len(returnBtns) != 5 {
		t.Fatalf("expected 5 return-form buttons, got %d", len(returnBtns))
	}
	for i, btn := range returnBtns {
		if btn.Attr("type") != "button" {
			t.Fatalf("return-form button %d missing type=\"button\": %+v", i, btn.Attrs)
		}
	}

	// Isolated netlify+recaptcha page must NOT load Google recaptcha/api.js.
	netCapOnlyPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/c.md":     "+++\nfragment = \"contact\"\nweight = 10\nnetlify = true\n[recaptcha]\n  sitekey = \"ignored-key\"\n+++\n",
	})
	netCapDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, netCapOnlyPub, "index.html"))
	testkit.MustFindOne(t, netCapDOM, testkit.Query{Tag: "div", HasAttrs: []string{"netlify-recaptcha"}}, "isolated netlify-recaptcha")
	for _, s := range netCapDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "recaptcha/api.js") || strings.Contains(s.Attr("data-consent-src"), "recaptcha/api.js") {
			t.Fatalf("netlify=true must suppress Google recaptcha/api.js, got %+v", s.Attrs)
		}
	}

	// consent = false leaves reCAPTCHA ungated; provider = "custom" marks data-consent-custom-gated.
	freeCapPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/c.md":     "+++\nfragment = \"contact\"\nweight = 10\nconsent = false\n[recaptcha]\n  sitekey = \"k1\"\n+++\n",
	})
	freeCapDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, freeCapPub, "index.html"))
	if freeCapDOM.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("consent = false contact recaptcha must not render facade")
	}
	testkit.MustFindOne(t, freeCapDOM, testkit.Query{Tag: "button", Class: "g-recaptcha"}, "ungated g-recaptcha")
	if !slices.ContainsFunc(freeCapDOM.FindAll(testkit.Query{Tag: "script"}), func(s *testkit.HTMLNode) bool {
		return s.Attr("src") == "https://www.google.com/recaptcha/api.js?render=explicit"
	}) {
		t.Fatal("consent = false contact recaptcha must emit live api.js src")
	}

	customCapPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/c.md":     "+++\nfragment = \"contact\"\nweight = 10\n[recaptcha]\n  sitekey = \"k2\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params.privacy]\n  provider = \"custom\"\n[params.privacy.external]\n  script_attr = \"data-usercentrics\"\n  value_mode = \"service\"\n"))
	customCapDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, customCapPub, "index.html"))
	testkit.MustFindOne(t, customCapDOM, testkit.Query{Class: "g-recaptcha-container", Attrs: map[string]string{"data-consent-custom-gated": "true"}}, "custom cmp gated recaptcha container")
}

func TestContactRecaptchaBooleanAndDuplicateFormName(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/c1.md":    "+++\nfragment = \"contact\"\nweight = 10\nform_name = \"shared\"\npost_url = \"/x\"\n+++\n",
		"content/_index/c2.md":    "+++\nfragment = \"contact\"\nweight = 20\nform_name = \"shared\"\npost_url = \"/x\"\n+++\n",
		"content/_index/c3.md":    "+++\nfragment = \"contact\"\nweight = 30\nrecaptcha = true\npost_url = \"/x\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "contact-dup-bool/index.html")
	dom := testkit.ParseHTML(html)

	testkit.AssertUniqueIDs(t, dom, "contact-dup-bool/index.html")

	f1 := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "c1"}, "#c1"), testkit.Query{Tag: "form"}, "c1 form")
	f2 := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "c2"}, "#c2"), testkit.Query{Tag: "form"}, "c2 form")
	if f1.ID() != "shared" || f1.Attr("name") != "shared" {
		t.Fatalf("unexpected first contact form attrs: %+v", f1.Attrs)
	}
	if f2.ID() != "shared-c2" || f2.Attr("name") != "shared" {
		t.Fatalf("unexpected second contact form attrs: %+v", f2.Attrs)
	}

	f3 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "c3"}, "#c3")
	testkit.MustFindOne(t, f3, testkit.Query{Tag: "button", Class: "submit-btn"}, "#c3 submit-btn")
	if f3.FindOne(testkit.Query{Tag: "button", Class: "g-recaptcha"}) != nil {
		t.Fatal("boolean recaptcha = true without sitekey table should not render .g-recaptcha button")
	}
	if strings.Contains(html, "https://www.google.com/recaptcha/api.js") {
		t.Fatal("boolean recaptcha = true without sitekey table should not load recaptcha script")
	}
}

func TestContactNoIDCollisionWithDocsHeadings(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\nform_name = \"contact\"\npost_url = \"/x\"\n" +
			"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.phone]\n  text = \"Phone\"\n[fields.message]\n  text = \"Message\"\n+++\n",
		"content/_index/docs.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Docs\"\n+++\n" +
			"## Contact\n\n## Name\n\n## Email\n\n## Phone\n\n## Message\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "contact-headings/index.html")
	dom := testkit.ParseHTML(html)

	testkit.AssertUniqueIDs(t, dom, "contact-headings/index.html")
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "contact-fragment"}, "disambiguated section#contact-fragment")
	form := testkit.MustFindOne(t, sec, testkit.Query{Tag: "form"}, "disambiguated contact form")
	if form.ID() == "" || form.ID() == "contact" {
		t.Fatalf("expected disambiguated <form> id (not 'contact'), got %q", form.ID())
	}
	testkit.MustFindOne(t, dom, testkit.Query{Tag: "h2", ID: "contact"}, "h2#contact")
}
