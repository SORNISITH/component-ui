# component-ui: Small UI parts for Go pages

**[Example](https://sornisith.github.io/example/component-ui)**

Button, field, select, card, product card, badge, message, table, panel, code, fold, steps, menu and honeycomb for `html/template`. Every `*-ui` module can use them, so all pages look the same. No routes, no JavaScript, no other libraries.

![component-ui](screenshot.png)

## Configuration

```go
page, err := template.New("page.html").Funcs(componentui.Funcs()).ParseFS(web, "web/page.html")
```

```html
<style>{{componentCSS}}</style> <!-- before your own CSS -->

<form method="post">
  {{field "Email" "email" "email"}}
  {{select "Size" "size" "S" "M" "L"}}
  {{button "Save" "primary"}}
</form>
```

### Components

| In the page | Class | Looks |
| --- | --- | --- |
| `{{button "Save" "primary"}}` | `nz-button` | `primary`, `bad` |
| `{{buttonLink "Shop" "/shop" "primary"}}` | `nz-button` | `primary`, `bad` |
| `{{field "Email" "email" "email"}}` | `nz-field` | type: `text` (default), `email`, `tel`, `number`, `date`, `password`, `search`, `url`, `textarea` |
| `{{select "Size" "size" "S" "M"}}` | `nz-field` | - |
| `{{card "Tea" "From Kampot"}}` | `nz-card` | - |
| `{{productCard .}}` | `nz-product` | a `componentui.Product`, see below |
| `{{badge "New" "good"}}` | `nz-badge` | `good`, `bad`, `warn` |
| `{{message "Saved" "good"}}` | `nz-message` | `good`, `bad`, `warn` |
| `{{table "Name \| Price" "Tea \| $4"}}` | `nz-table` | the first text is the head |
| `{{panel "Orders" (table "Name" "Tea")}}` | `nz-panel` | a text or another component inside |
| `{{code "go run ."}}` | `nz-code` | - |
| `{{fold "Is it free?" "Yes"}}` | `nz-fold` | a text or another component inside |
| `{{steps "Order \| Choose a tea" "Pay \| With KHQR"}}` | `nz-steps` | title and text of each step |
| `{{menu "Shop" .Path "Orders \| /orders" "Users \| /users"}}` | `nz-menu` | `.Path`: the open page, its link is marked |
| `{{hive "My app" "Login \| Shop" "Files \| *My module \| Email"}}` | `nz-hive` | one text for each row, `*`: the orange cell |

## Product card

```go
products := []componentui.Product{{
	Name: "Green tea", Price: "$4.50",
	Href:  "/p/green-tea",                                   // a click on the card
	Image: "/art/tea.jpg", HoverImage: "/art/tea-open.jpg", // under the mouse
	Action: "add-to-cart", ActionText: "Add to cart", Value: "12",
}}
```

```html
{{range .Products}}{{productCard .}}{{end}}
<p id="note" role="status"></p>

<script src="/web/page.js" defer></script>
```

`page.js`:

```js
// the component says what was clicked, your page does the work
const actions = {
  'add-to-cart': async id => {
    const r = await fetch('/api/shop/cart', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ variant_id: id, quantity: 1 }) });
    if (!r.ok) throw new Error('Not added, try again.');
    return 'Added to the cart.';
  },
};
document.addEventListener('click', async e => {
  const b = e.target.closest('[data-action]'), note = document.getElementById('note');
  if (!b || !actions[b.dataset.action]) return;
  b.disabled = true;
  try { note.textContent = await actions[b.dataset.action](b.dataset.value); } catch (error) { note.textContent = error.message; } finally { b.disabled = false; }
});
```

| You want | Field | JavaScript |
| --- | --- | --- |
| Open a page | `Href` | none |
| Another picture under the mouse | `HoverImage`; not on phones | none |
| Do something | `Action`, `ActionText`, `Value` | in your page, see above |

- The same works for your own buttons: `<button class="nz-button" data-action="like" data-value="12">`.

## Custom

```html
<!-- more attributes, or your own data: use the class -->
<button class="nz-button primary" type="button" id="buy" disabled>Buy</button>
<div class="nz-card"><h3>{{.Name}}</h3>{{badge "New"}}</div>

<!-- change one component, after componentCSS -->
<style>.nz-button{text-transform:uppercase}</style>
```

```go
err := themeui.New(themeui.Config{Router: r, Theme: themeui.Nord}).Init() // colors of all components
```

- A block that `layout-ui` can move: put the components in `<section part="products">`.

## API

- `componentui.Funcs() template.FuncMap`, `componentui.CSS() string`
- `Button(text, look...)`, `ButtonLink(text, href, look...)`, `Field(label, name, kind...)`, `Select(label, name, options...)`, `Card(title, text)`, `ProductCard(product)`, `Badge(text, look...)`, `Message(text, look...)`, `Table(rows...)`, `Panel(title, body)`, `Code(text)`, `Fold(title, body)`, `Steps(steps...)`, `Menu(label, now, links...)`, `Hive(label, rows...)`: `(template.HTML, error)`

## Limits

- A wrong look or type is an error when the page is made.
- `table`, `steps`, `menu` and `hive` split at `|`: for data of users write the HTML with the class, like `nz-table`.
- `hive`: every word is a new line; up to 3 words with 8 letters fit in a cell.
