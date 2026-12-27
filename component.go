// Package componentui:
//
//	page := template.New("page.html").Funcs(componentui.Funcs())
//
// In the page: <style>{{componentCSS}}</style>  {{field "Email" "email" "email"}}  {{button "Save" "primary"}}
// Custom: your CSS after it: .nz-button{text-transform:uppercase}, or the classes in your own HTML
package componentui

import (
	_ "embed"
	"fmt"
	"html/template"
	"slices"
	"strings"
)

//go:embed web/component.css
var css string

//go:embed web/component.html
var source string

var parts = template.Must(template.New("component").Parse(source))

var (
	looks      = []string{"", "good", "bad", "warn"}
	buttons    = []string{"", "primary", "bad"}
	inputTypes = []string{"text", "email", "tel", "number", "date", "password", "search", "url", "textarea"}
)

// CSS [Public]: returns the CSS of all components, in the colors of theme-ui.
func CSS() string { return css }

// Funcs [Public]: returns the components as functions for html/template.
func Funcs() template.FuncMap {
	return template.FuncMap{
		"componentCSS": func() template.CSS { return template.CSS(css) },
		"button":       Button, "buttonLink": ButtonLink, "field": Field, "select": Select,
		"card": Card, "productCard": ProductCard, "badge": Badge, "message": Message, "table": Table,
		"panel": Panel, "code": Code, "fold": Fold, "steps": Steps, "menu": Menu, "hive": Hive,
	}
}

// Button [Public]: a button that sends its form; look: "primary", "bad".
func Button(text string, look ...string) (template.HTML, error) {
	return ButtonLink(text, "", look...)
}

// ButtonLink [Public]: a link that looks like a button.
func ButtonLink(text, href string, look ...string) (template.HTML, error) {
	class, err := one("button", "look", buttons, look)
	return draw("button", map[string]any{"Text": text, "Href": href, "Look": class}, err)
}

// Field [Public]: a label with its field; kind: "text" (default), "email", "tel", "number", "date", "password", "search", "url", "textarea".
func Field(label, name string, kind ...string) (template.HTML, error) {
	if len(kind) == 0 {
		kind = inputTypes[:1]
	}
	input, err := one("field", "type", inputTypes, kind)
	return draw("field", map[string]any{"Label": label, "Name": name, "Type": input}, err)
}

// Select [Public]: a label with a list to choose from.
func Select(label, name string, options ...string) (template.HTML, error) {
	return draw("select", map[string]any{"Label": label, "Name": name, "Options": options}, nil)
}

// Card [Public]: a box with a title and a text.
func Card(title, text string) (template.HTML, error) {
	return draw("card", map[string]any{"Title": title, "Text": text}, nil)
}

// Product [Public]: what a product card shows; an empty field is left out.
type Product struct {
	Name       string
	Price      string // "$4.50"
	Href       string // "/p/green-tea", a click on the card opens it
	Image      string // "/art/tea.jpg"
	HoverImage string // "/art/tea-open.jpg", under the mouse
	Action     string // "add-to-cart", data-action of the button; your page does the work
	ActionText string // "Add to cart"
	Value      string // "12", data-value of the button
}

// ProductCard [Public]: a card with picture, name, price, link and one button.
func ProductCard(p Product) (template.HTML, error) {
	var err error
	if p.Name == "" || (p.Action == "") != (p.ActionText == "") {
		err = fmt.Errorf("component-ui: productCard %q needs Name, and Action together with ActionText", p.Name)
	}
	return draw("product", map[string]any{"P": p}, err)
}

// Badge [Public]: a small word in a box; look: "good", "bad", "warn".
func Badge(text string, look ...string) (template.HTML, error) {
	class, err := one("badge", "look", looks, look)
	return draw("badge", map[string]any{"Text": text, "Look": class}, err)
}

// Message [Public]: a line that tells what happened; look: "good", "bad", "warn".
func Message(text string, look ...string) (template.HTML, error) {
	class, err := one("message", "look", looks, look)
	return draw("message", map[string]any{"Text": text, "Look": class}, err)
}

// Table [Public]: a table, one text for each row: "Name | Price", "Tea | $4"; the first is the head.
func Table(rows ...string) (template.HTML, error) {
	if len(rows) == 0 {
		return "", fmt.Errorf("component-ui: table needs a head, like %q", "Name | Price")
	}
	cells := split(rows)
	return draw("table", map[string]any{"Head": cells[0], "Rows": cells[1:]}, nil)
}

// Panel [Public]: a box with a title bar; body: a text or another component.
func Panel(title string, body any) (template.HTML, error) {
	return draw("panel", map[string]any{"Title": title, "Body": body}, nil)
}

// Code [Public]: a box with code.
func Code(text string) (template.HTML, error) {
	return draw("code", map[string]any{"Text": text}, nil)
}

// Fold [Public]: a line that opens and closes; body: a text or another component.
func Fold(title string, body any) (template.HTML, error) {
	return draw("fold", map[string]any{"Title": title, "Body": body}, nil)
}

// Steps [Public]: steps next to each other, one text for each: "Order | Choose a tea".
func Steps(steps ...string) (template.HTML, error) {
	cells, err := pairs("steps", "Order | Choose a tea", steps)
	return draw("steps", map[string]any{"Steps": cells}, err)
}

// Menu [Public]: links below each other, "Orders | /orders"; now: the address of the open page.
func Menu(label, now string, links ...string) (template.HTML, error) {
	cells, err := pairs("menu", "Orders | /orders", links)
	return draw("menu", map[string]any{"Label": label, "Now": now, "Links": cells}, err)
}

// Hive [Public]: a honeycomb, one text for each row: "Login | Shop"; "*Your module" is the orange cell.
func Hive(label string, rows ...string) (template.HTML, error) {
	type line struct {
		Y    int
		Text string
	}
	type cell struct {
		Class string
		X, Y  int
		Lines []line
	}
	const stepX, stepY = 112, 97
	table, longest := split(rows), 0
	for _, row := range table {
		longest = max(longest, len(row))
	}
	var cells []cell
	width := 0
	for r, row := range table {
		x := 56 + (longest-len(row))*stepX/2
		if (len(table[0])-len(row)+r)%2 != 0 { // rows of the same length: half a cell to the side
			x += stepX / 2
		}
		for i, text := range row {
			c := cell{Class: fmt.Sprintf("row%d", r%4), X: x + i*stepX, Y: 64 + r*stepY}
			if name, yours := strings.CutPrefix(text, "*"); yours {
				c.Class, text = "yours", name
			}
			words := strings.Fields(text)
			for w, word := range words {
				c.Lines = append(c.Lines, line{20*w - 10*(len(words)-1), word})
			}
			cells, width = append(cells, c), max(width, c.X+56)
		}
	}
	return draw("hive", map[string]any{"Label": label, "Width": width, "Height": 128 + max(0, len(table)-1)*stepY, "Cells": cells}, nil)
}

// split [Private]: cuts each row at "|".
func split(rows []string) [][]string {
	cells := make([][]string, len(rows))
	for i, row := range rows {
		for cell := range strings.SplitSeq(row, "|") {
			cells[i] = append(cells[i], strings.TrimSpace(cell))
		}
	}
	return cells
}

// pairs [Private]: cuts each row into exactly two cells.
func pairs(component, example string, rows []string) ([][]string, error) {
	cells := split(rows)
	for i, row := range cells {
		if len(row) != 2 {
			return nil, fmt.Errorf("component-ui: %s needs texts like %q, not %q", component, example, rows[i])
		}
	}
	return cells, nil
}

// one [Private]: returns the one value that is given, "" without one.
func one(component, what string, allowed, values []string) (string, error) {
	if len(values) == 0 {
		return "", nil
	}
	if len(values) > 1 || !slices.Contains(allowed, values[0]) {
		return "", fmt.Errorf("component-ui: %s has no %s %q, only %s", component, what, values, strings.TrimPrefix(strings.Join(allowed, ", "), ", "))
	}
	return values[0], nil
}

// draw [Private]: writes one component as safe HTML.
func draw(name string, data map[string]any, err error) (template.HTML, error) {
	if err != nil {
		return "", err
	}
	var out strings.Builder
	err = parts.ExecuteTemplate(&out, name, data)
	return template.HTML(out.String()), err
}
