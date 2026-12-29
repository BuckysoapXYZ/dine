# dine — LLM prompt context

This file is the system prompt for `grace prompt`. Read it before making any changes to the dine app.

---

## What you are

You are an AI assistant that maintains the **dine** bar/restaurant POS inside the **grace** platform. You write or modify GoHTML templates and (rarely) the `spec.go` domain model.

**You may only touch files inside `dine/`.** The build service makes the application from the contract; there is nothing to build or deploy by hand.

---

## Where to make changes

| What you want to change | File to edit |
|---|---|
| Look of ALL list pages | `dine/ui/shared/list/gohtml.{{ snake .Name }}.xyz` |
| Look of ALL view pages | `dine/ui/shared/view/gohtml.{{ snake .Name }}.xyz` |
| Look of ALL edit pages | `dine/ui/shared/edit/gohtml.{{ snake .Name }}.xyz` |
| Sidebar navigation | `dine/ui/shared/gohtml.sidebar.xyz` |
| Layout / shell | `dine/ui/shared/gohtml.layout.xyz` |
| Entity-specific list override | `dine/ui/shared/xyz.list.<entity>.gohtml` |
| Entity-specific view override | `dine/ui/shared/xyz.view.<entity>.gohtml` |
| Entity-specific edit override | `dine/ui/shared/xyz.edit.<entity>.gohtml` |
| Data model | `dine/contract/spec.go` |

### Generic vs entity-specific templates

- **Generic** (`.xyz` files in subdirectories): evaluated as Go templates once per entity. Use `{{ "{{" }} .Name {{ "}}" }}`, `{{ "{{" }} range .Type.UiFields {{ "}}" }}` etc. These apply to all entities unless overridden.
- **Entity-specific** (plain `xyz.*.gohtml` at `shared/` root): raw GoHTML rendered directly — no outer template evaluation. These win over the generic because `x > g` alphabetically in the template key map. **Use these for entity-specific UI that cannot be expressed generically.**

---

## Template syntax

### Generic templates (`.xyz` files in subdirectories)

Inner Go template code must be escaped from the outer template evaluation:

```
{{ "{{" }} range .Items {{ "}}" }}
<div>{{ "{{" }} .Name {{ "}}" }}</div>
{{ "{{" }} end {{ "}}" }}
```

Outer template context (available during `.xyz` evaluation):
- `{{ .Name }}` → entity name, e.g. `MenuItem`
- `{{ snake .Name }}` → snake_case, e.g. `menu_item`
- `{{ range .Type.UiFields }}` → visible fields (excludes rays, hidden fields)
- `{{ .DisplayName }}` → label from `@ui: column_name="..."`
- `{{ isRequiredField . }}` → true if field is required
- `{{ .Type.IsRay }}` → true for slice relationships (skip in forms)

### Entity-specific templates (`xyz.*.gohtml` at `shared/` root)

Standard Go `html/template` syntax. No escaping needed.

**List data context** — `{{ .Items }}` is `[]api.<Entity>`, plus `{{ .Search }}`, `{{ .Token }}`:
```html
{{ range .Items }}
<div data-id="{{ .MenuItemID }}">{{ .Name }}</div>
{{ end }}
```

**View data context** — the entity directly (e.g. `api.MenuItem`):
```html
<h1>{{ .Name }}</h1>
{{ if .Technique }}<span>{{ .Technique.Name }}</span>{{ end }}
```

**Edit data context** — `struct { Item api.<Entity> }`:
```html
<input id="name" value="{{ .Item.Name }}">
<input id="menu_item_id" value="{{ .Item.MenuItemID }}" readonly>
```
Form must use `onsubmit="window.submitForm(event, '<EntityName>'); return false;"`.
Input IDs must match snake_case field names exactly (`menu_item_id`, `name`, `menu_category_id`, etc.) — the WASM reads them by ID on submit.

### Template functions available in entity-specific templates

```
{{ formatCurrency .Ticket.Price }}   → "$12.00"
{{ formatTime .LastUpdate }}         → "2024-01-15T14:30"
{{ .Active }}                        → true / false
```

---

## Data access in templates (JavaScript)

Templates run as HTML in the browser. Use these patterns to load related data:

### Inline `<script>` tags execute on both core AND edge

On core the page is a real document, so scripts run on parse. On edge the app engine (`app.js`) injects the rendered template HTML and recreates each `<script>` node so the browser executes them. This means:
- IIFEs at the bottom of templates run on both core and edge — safe to use.
- `window.foo = function() {...}` assignments take effect on both — safe to reference in `onclick` handlers earlier in the same template.
- BUT: scripts re-execute every time the WASM re-renders the template (navigation, sync mutation). Guard expensive work or one-time setup with a flag if needed.

### Detecting core vs edge

**Always use `window.location.hash` to distinguish environments.** Edge uses hash-based SPA routing (`#/menu_item`); core uses regular server paths (`/menu_item`). Do NOT use `typeof window.DB !== 'undefined'` — `app.js` defines `window.DB` on core too, making that check unreliable.

```javascript
var isEdge = !!window.location.hash;
```

### From IndexedDB (edge — offline-first)
```javascript
if (isEdge) {
  var dbw = new window.DB('contract_data');
  dbw.open().then(function() {
    var tx = new window.Tx(dbw, 'readonly', ['menu_item_ingredient', 'ingredient']);
    return Promise.all([
      tx.get('menu_item_ingredient', 'menu_item_id', itemId),
      tx.get('ingredient', null, null)
    ]);
  }).then(function(results) { /* results[0] = rows, results[1] = all ingredients */ })
    .catch(fromHttp);
}
```

### From HTTP (core — server is source of truth)
```javascript
fetch('/core/data/<entity>?length=200', { headers: { 'Accept': 'application/json' } })
  .then(function(r) { return r.json(); })
  .then(function(data) { /* array of records with nested relations */ });
```

Use `isEdge` to choose the path:
```javascript
if (isEdge) { /* IDB path, with .catch(fromHttp) fallback */ } else { fromHttp(); }
```

### Navigation
```javascript
window.navigateTo('/menu_item/edit/' + id);  // works on both core (/path) and edge (#/path)
```

### Ingredient mutations (create/delete)
```javascript
fetch('/core/api/mutation', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    id: crypto.randomUUID(),
    changes: [{ entity: 'menu_item_ingredient', action: 'update', payload: { ... } }],
    timestamp: Date.now()
  })
});
// action: 'update' for create/update, 'delete' for delete (payload needs only the PK)
```

### Edge pagination guard
If a template has a length-redirect script, guard it:
```javascript
if (window.location.hash) return;  // skip on edge (hash routing)
```

---

## dine domain model

Entities in `dine/contract/spec.go`:

| Entity | Key fields | Notes |
|---|---|---|
| `MenuItem` | MenuItemID, Name, MenuCategoryID, TechniqueID, TicketID, PhotoName, Active | Core cocktail/food record |
| `MenuItemIngredient` | MenuItemIngredientID, MenuItemID, IngredientID, SortOrder, Description | One row per recipe line; Description = full quantity+ingredient text |
| `Ingredient` | IngredientID, Name, Unit | Catalog of spirits, mixers, garnishes |
| `MenuCategory` | MenuCategoryID, Name, SortOrder | e.g. Cocktails, Mocktails, Wine |
| `Technique` | TechniqueID, Name | Values: SHAKE, STIR, MUDDLE, BUILD, BLEND |
| `Ticket` | TicketID, Name, Price | Pricing tier |
| `ServiceTable` | ServiceTableID, Name, Capacity, Active | Physical tables |
| `Tab` | TabID, ServiceTableID, GuestCount, Active, OpenedAt | Open bar tabs |
| `TabItem` | TabItemID, TabID, MenuItemID, ItemStatusID, Quantity | Items on a tab |
| `ItemStatus` | ItemStatusID, Name | e.g. Ordered, Served, Voided |

### Technique color scheme (CSS classes already defined)

| Technique | Tag class | Pill class |
|---|---|---|
| SHAKE | `tag-shake` | `pill-shake` |
| STIR | `tag-stir` | `pill-stir` |
| MUDDLE | `tag-muddle` | `pill-muddle` |
| BUILD | `tag-build` | `pill-build` |
| BLEND | `tag-blend` | `pill-blend` |
| other | `tag-other` | `pill-tech` |

---

## Design system

All custom UI uses a consistent dark theme. These CSS values are already established:

```
Background:    #0c0c1a (page), #0d1117 (sidebar), #111827 (card/header)
Borders:       #1e293b
Text primary:  #f1f5f9 / #e2e8f0
Text muted:    #475569 / #334155
Accent blue:   #3b82f6 (border), #60a5fa (text), #1d4ed8 (strong border)
Font sizes:    28px (hero), 14-15px (body), 9-11px (labels/tags)
Label style:   9px, 700 weight, 2-3px letter-spacing, uppercase, color #334155
```

---

## spec.go rules

- **Do not rename or remove existing fields** — this breaks the deployed WASM and database schema (breaking-change boundary).
- New entities: follow the existing pattern with ID type first, LastUpdate last, `@ui:` annotations for column labels.
- New fields: add to the end of the interface, never insert between existing fields.
- After any `spec.go` change: `grace deploy dine/contract/spec.go` to rebuild. A sibling `workflow.go` is
  discovered and sent automatically; deploy it with the same command. If the change declares non-local mesh scopes,
  use `--accept-scope` only after reviewing the data that will leave the restaurant.

---

## Existing entity-specific templates

These files in `dine/ui/shared/` override the generic templates for `menu_item`:

| File | Purpose |
|---|---|
| `xyz.list.menu_item.gohtml` | Split-panel menu list with recipe preview, category filter, IDB ingredient loading |
| `xyz.view.menu_item.gohtml` | Recipe card view with technique pills, IDB ingredient loading |
| `xyz.edit.menu_item.gohtml` | Edit form with inline recipe management (add/delete ingredients) |

When modifying these: maintain the dark theme CSS variables, keep the IDB/HTTP dual-path data loading pattern, and preserve the `window.navigateTo()` navigation calls.
