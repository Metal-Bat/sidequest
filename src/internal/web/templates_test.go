package web

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestGuildNavigation(t *testing.T) {
	templates, err := template.New("").Funcs(templateFunctions()).ParseGlob("../../templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name          string
		data          Data
		wantAdminLink bool
	}{
		{name: "visitor", data: Data{Page: "login"}},
		{name: "member", data: Data{Page: "home", User: User{ID: 1, Username: "hero"}}},
		{name: "admin", data: Data{Page: "home", User: User{ID: 2, Username: "guildmaster", IsAdmin: true}}, wantAdminLink: true},
		{name: "recruitment", data: Data{Page: "admin-users", User: User{ID: 2, Username: "guildmaster", IsAdmin: true}}, wantAdminLink: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var page bytes.Buffer
			if err := templates.ExecuteTemplate(&page, "layout", tc.data); err != nil {
				t.Fatal(err)
			}
			hasAdminLink := strings.Contains(page.String(), `href="/admin/users/new"`)
			if hasAdminLink != tc.wantAdminLink {
				t.Fatalf("admin navigation visible = %v, want %v", hasAdminLink, tc.wantAdminLink)
			}
			if strings.Contains(page.String(), "ZgotmplZ") {
				t.Fatal("template produced unsafe attribute placeholder")
			}
		})
	}
}

func TestHTMXMarkup(t *testing.T) {
	templates, err := template.New("").Funcs(templateFunctions()).ParseGlob("../../templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, template, want, reason string
	}{
		{"shared queue", "layout", `hx-sync:inherited="body:queue all"`, "HTMX 4 only inherits marked attributes, so quest actions would stop queueing"},
		{"form closes", "quest-form", `hx-swap="innerHTML swapEmpty:true"`, "HTMX 4 leaves the target alone after out-of-band responses, so a created quest would keep its form open"},
		{"feedback stays", "mutation", `id="feedback" hx-swap-oob="innerHTML"`, "HTMX 4 drops queued responses whose target was replaced, so quest actions would not show"},
		{"suggestion stays", "mutation", `id="chosen-quest" hx-swap-oob="innerHTML"`, "HTMX 4 drops queued responses whose target was replaced, so suggestions would not show"},
		{"die tumbles", "pick", `class="die die-rolled"`, "a rolled die needs both classes to keep its size and tumble"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var page bytes.Buffer
			if err := templates.ExecuteTemplate(&page, tc.template, Data{Roll: 12, Page: "home", Action: "accept", User: User{ID: 1, Username: "hero"}}); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(page.String(), tc.want) {
				t.Fatalf("missing %s: %s", tc.want, tc.reason)
			}
		})
	}
}
