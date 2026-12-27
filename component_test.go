package componentui

import (
	"html/template"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func render(source string, data any) (string, error) {
	page, err := template.New("page").Funcs(Funcs()).Parse(source)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	err = page.Execute(&out, data)
	return out.String(), err
}

func TestComponents(t *testing.T) {
	for source, want := range map[string]string{
		`{{button "Save"}}`:                               `<button class="nz-button ">Save</button>`,
		`{{button "Save" "primary"}}`:                     `<button class="nz-button primary">Save</button>`,
		`{{buttonLink "Shop" "/shop?a=1" "primary"}}`:     `<a class="nz-button primary" href="/shop?a=1">Shop</a>`,
		`{{field "Email" "email" "email"}}`:               `<label class="nz-field"><span>Email</span><input name="email" type="email"></label>`,
		`{{field "Name" "name"}}`:                         `type="text"`,
		`{{field "Text" "text" "textarea"}}`:              `<textarea name="text" rows="4"></textarea>`,
		`{{select "Size" "size" "S" "M"}}`:                `<select name="size"><option>S</option><option>M</option></select>`,
		`{{card "Tea" "From Kampot"}}`:                    `<h3>Tea</h3><p>From Kampot</p>`,
		`{{badge "New" "good"}}`:                          `<span class="nz-badge good">New</span>`,
		`{{message "Not saved" "bad"}}`:                   `role="alert"`,
		`{{message "Saved" "good"}}`:                      `role="status"`,
		`{{table "Name | Price" "Tea | $4"}}`:             `<thead><tr><th>Name</th><th>Price</th></tr></thead><tbody><tr><td>Tea</td><td>$4</td></tr></tbody>`,
		`{{panel "Orders" (table "Name" "Tea")}}`:         `<h2>Orders</h2><div><div class="nz-scroll">`,
		`{{panel . .}}{{fold . .}}{{code .}}`:             `<div>&#34;&gt;&lt;script&gt;</div>`,
		`{{fold "Free?" "Yes"}}`:                          `<summary>Free?</summary><div>Yes</div>`,
		`{{code "a < b"}}`:                                `<pre class="nz-code" tabindex="0">a &lt; b</pre>`,
		`{{steps "Order | Tea"}}`:                         `<li><b>Order</b><span>Tea</span></li>`,
		`{{menu "Shop" "/b" "A | /a" "B | /b"}}`:          `<a href="/a">A</a><a href="/b" aria-current="page">B</a>`,
		`{{menu "Shop" "" "A | javascript:alert(1)"}}`:    `href="#ZgotmplZ"`,
		`{{hive . . "*Your module"}}`:                     `<g class="yours" transform="translate(112 161)">`,
		`{{hive "None"}}`:                                 `viewBox="0 0 0 128"`,
		`<style>{{componentCSS}}</style>`:                 `.nz-button{`,
		`{{card . .}}{{button .}}{{table .}}`:             `&lt;script&gt;`,
		`{{field "Name" .}}{{select . . .}}{{message .}}`: `name="&#34;&gt;&lt;script&gt;`,
		`{{buttonLink "Bad" "javascript:alert(1)"}}`:      `href="#ZgotmplZ"`,
	} {
		got, err := render(source, `"><script>`)
		if err != nil || !strings.Contains(got, want) || strings.Contains(got, "<script") {
			t.Errorf("%s = %s, %v", source, got, err)
		}
	}
	for _, source := range []string{`{{button "Save" "red"}}`, `{{badge "New" "good" "bad"}}`, `{{field "File" "file" "file"}}`, `{{table}}`, `{{steps "Order"}}`, `{{menu "Shop" "" "A | /a | b"}}`} {
		if got, err := render(source, nil); err == nil {
			t.Errorf("%s = %s, want an error", source, got)
		}
	}
}

func TestProductCard(t *testing.T) {
	tea := Product{Name: "Tea <1>", Price: "$4.50", Href: "/p/tea", Image: "/tea.jpg", HoverImage: "/open.jpg", Action: "add-to-cart", ActionText: "Add", Value: `1"2`}
	got, err := render(`{{range .}}{{productCard .}}{{end}}`, []Product{tea})
	for _, want := range []string{`<a href="/p/tea">Tea &lt;1&gt;</a>`, `src="/tea.jpg"`, `class="hover" src="/open.jpg"`, `data-action="add-to-cart" data-value="1&#34;2"`, "$4.50"} {
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("without %s: %s, %v", want, got, err)
		}
	}
	got, err = render(`{{productCard .}}`, Product{Name: "Tea"})
	if err != nil || strings.Contains(got, "<img") || strings.Contains(got, "<button") || strings.Contains(got, "href") {
		t.Errorf("only a name: %s, %v", got, err)
	}
	if got, _ = render(`{{productCard .}}`, Product{Name: "Tea", Href: "javascript:alert(1)"}); strings.Contains(got, "javascript:") {
		t.Error(got)
	}
	for _, wrong := range []Product{{}, {Name: "Tea", Action: "buy"}, {Name: "Tea", ActionText: "Buy"}} {
		if _, err := ProductCard(wrong); err == nil {
			t.Errorf("%+v works", wrong)
		}
	}
}

func TestHiveCellsFit(t *testing.T) {
	for _, rows := range [][]string{{"a|b|c", "a|b|c|d", "a|b|c"}, {"a|b", "a|b", "a|b"}, {"a", "a|b|c"}, {"a|b|c", "a"}} {
		got, err := Hive("Test", rows...)
		if err != nil {
			t.Fatal(err)
		}
		var cells [][2]int
		for _, m := range regexp.MustCompile(`translate\((\d+) (\d+)\)`).FindAllStringSubmatch(string(got), -1) {
			x, _ := strconv.Atoi(m[1])
			y, _ := strconv.Atoi(m[2])
			for _, c := range cells {
				if dx, dy := x-c[0], y-c[1]; dy == 0 && dx < 112 || dy == 97 && dx%112 == 0 {
					t.Errorf("%q: %v lies on %d %d", rows, c, x, y)
				}
			}
			cells = append(cells, [2]int{x, y})
		}
	}
}

func TestCSSStaysInside(t *testing.T) {
	if strings.Count(CSS(), "{") != strings.Count(CSS(), "}") {
		t.Error("a bracket is missing")
	}
	inside := regexp.MustCompile(`^\.nz-(button|field|card|product|badge|message|table|scroll|panel|code|fold|steps|menu|hive)\b`)
	for _, rule := range regexp.MustCompile(`([^{}]+)\{`).FindAllStringSubmatch(CSS(), -1) {
		if strings.HasPrefix(strings.TrimSpace(rule[1]), "@media") {
			continue
		}
		selectors := strings.NewReplacer(":is(", "", ":where(", "", ")", "").Replace(strings.TrimSpace(rule[1]))
		for selector := range strings.SplitSeq(selectors, ",") {
			if !inside.MatchString(selector) {
				t.Errorf("%s changes the page of others", selector)
			}
		}
	}
}
