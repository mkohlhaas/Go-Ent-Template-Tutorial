# Ent Template Tutorial — Step by Step

A hands-on learning project for **Ent v0.14.6 codegen templates**.

This project teaches you how Ent's code generation template system works,
starting with a simple docs-generation example, then moving on to overriding
Ent's default `query.tmpl` and injecting your own custom methods into the
generated query builders. By the end, you'll have a version that
**actually compiles and runs**.

---

## Table of contents

1. [⚠️ Important: template replacement, not extension](#important-template-replacement-not-extension)
2. [Prerequisites](#prerequisites)
3. [Step 1 — Generate Markdown schema documentation from Ent schemas](#step-1-generate-markdown-schema-documentation-from-ent-schemas)
4. [Tips for authoring ent templates](#tips-for-authoring-ent-templates)
5. [Step 2 — Generate default Ent code (see what Ent produces)](#step-2-generate-default-ent-code-see-what-ent-produces)
6. [Step 3 — The `entc.Extension` interface](#step-3-the-entcextension-interface)
7. [Step 4 — Generate code with your custom templates](#step-4-generate-code-with-your-custom-templates)
8. [Step 5 — Understanding the template data model](#step-5-understanding-the-template-data-model)
9. [Step 6 — Built-in template functions](#step-6-built-in-template-functions)
10. [Step 7 — Anatomy of the complete template](#step-7-anatomy-of-the-complete-template)
11. [Step 8 — Complete compiling version](#step-8-complete-compiling-version)
12. [Mutations — create, update and delete](#mutations-create-update-and-delete)
13. [Project structure](#project-structure)
14. [Commands](#commands)
15. [Further reading](#further-reading)

---

<a id="important-template-replacement-not-extension"></a>
## ⚠️ Important: template replacement, not extension

In Ent v0.14.6, `entc.Extension.Templates()` **replaces** entire template blocks —
it does not extend them. When you override the `"query"` template, you replace
Ent's default `query.tmpl` entirely. Your template must reproduce **every
method** that Ent's generated code and runtime depend on (e.g. `Where`, `Limit`,
`First`, `All`, `Only`, `IDs`, `Count`, `Exist`, `Clone`, `GroupBy`, `Select`,
`prepareQuery`, etc.).

This is normally done by **copying the existing template**: start from Ent's
default `query.tmpl` in
`entgo.io/ent/entc/gen/template/builder/query.tmpl` and add your custom methods
on top of it, rather than writing the whole block from scratch.

---

## Prerequisites

- Go 1.27.5+
- Internet access for `go mod download`

---

## Step 1 Generate Markdown schema documentation from Ent schemas

Ent exposes the entire parsed schema graph (`*gen.Graph`) — field names, types,
comments, validators and edges — to its template engine. You can use that to
generate Markdown (or HTML) data-dictionary docs from your schemas. This is a
simple, self-contained example of how Ent templating works: you write a `.tmpl`
file, render it against `*gen.Graph`, and get Markdown out.

### 1. Create a docs template

Add `ent/extension/templates/docs.tmpl`:

```
{{ define "docs" }}
# Database Schema Documentation

Generated from the Ent schemas in `ent/schema/`. Regenerate with `make docs`
after changing a schema. Descriptions come from `.Comment("...")` on schema
fields and edges.

{{ range $n := $.Nodes }}
## {{ $n.Name }}

Table: `{{ $n.Table }}`{{ if $n.HasOneFieldID }} · ID field: `{{ $n.ID.Name }}`{{ end }}

### Fields

| Field | Type | Optional | Default | Comment |
| :--- | :--- | :--- | :--- | :--- |
{{- range $f := $n.Fields }}
| `{{ $f.Name }}` | `{{ $f.Type }}` | {{ $f.Optional }} | {{ $f.Default }} | {{ $f.Comment }} |
{{- end }}

{{ if $n.Edges }}
### Edges

| Edge | Target | Optional | Unique | Comment |
| :--- | :--- | :--- | :--- | :--- |
{{- range $e := $n.Edges }}
| `{{ $e.Name }}` | `{{ $e.Type.Name }}` | {{ $e.Optional }} | {{ $e.Unique }} | {{ $e.Comment }} |
{{- end }}
{{ end }}

---

{{ end }}
{{ end }}
```

The template iterates `$.Nodes` (the `gen.Graph` nodes) and, for each entity,
renders a field table and an edge table. `{{ $f.Comment }}` and `{{ $e.Comment }}`
call the `Comment()` methods on `gen.Field`/`gen.Edge`, which return the text
you passed to `.Comment("...")` in the schema.

### 2. Add a docs generator command

Create `cmd/generate-docs/main.go` which loads the schema graph with
`entc.LoadGraph`, renders `docs.tmpl` with Go's `text/template`, and writes
`docs/schema.md`.

### 3. Generate the docs

```bash
make docs
```

This writes `docs/schema.md`. For this tutorial's schemas it produces:

```markdown
## Post

Table: `posts` · ID field: `id`

### Fields

| Field | Type | Optional | Default | Comment |
| :--- | :--- | :--- | :--- | :--- |
| `title` | `string` | false | false | Post title |
| `content` | `string` | false | false | Post content |
| `published` | `bool` | false | true | Whether the post is published |

### Edges

| Edge | Target | Optional | Unique | Comment |
| :--- | :--- | :--- | :--- | :--- |
| `author` | `User` | false | true | Author of the post |
```

---

## Tips for authoring ent templates

When writing custom `entc` templates, `gopls` (and most LSPs) have limited type
intelligence inside `.tmpl` files:

- `gopls` treats `$` as `any`, so typing `$.` will **not**
  suggest `Nodes`, `Config`, or other `gen.Graph`/`gen.Type` members.
- Custom `ent` template functions (`pascal`, `camel`, `snake`, `extend`, …)
  are injected at runtime during codegen, so `gopls` doesn't know them unless
  they are standard `text/template` built-ins.
- What `gopls` **does** provide in `.tmpl` files: syntax/parse diagnostics
  (unclosed `{{ if }}` / `{{ range }}` blocks), template navigation (`gd` between
  `{{ template }}` and `{{ define }}`), built-in function completions, and
  document symbols (lists of `{{ define "..." }}` blocks). In Neovim, open the
  document symbols list with `<leader>ss`.

### Scratch `.go` file prototyping (recommended)

The most practical workaround is to prototype your logic in a `.go` file
where `gopls` knows the types, then copy the expressions into your `.tmpl`:

```go
package ent

import "entgo.io/ent/entc/gen"

func _(g *gen.Graph, n *gen.Type, f *gen.Field) {
    // Type "g.", "n." or "f." here to see all available fields & methods.
    g.
    n.
    f.
}
```

This repo keeps `cmd/scratch/scratch.go` as a ready-to-use scratch file for
exactly this purpose — edit it, run `gopls`/your completion client to explore
`g.`, `n.` and `f.`, then copy the working expressions into `docs.tmpl` or
`query.tmpl`.

For example, once you confirm `n.Fields` is `[]*gen.Field` and
`n.Receiver()` exists, you can write them into the template:

```
{{ range $n := $.Nodes }}
    {{ $n.Receiver }}
{{ end }}
```

### Template variable → Go method mapping

Some template variables in `.tmpl` files are shorthand for method calls on `*gen.Type` or `*gen.Graph`. You can confirm them in `cmd/scratch/scratch.go`:

| Template variable | Go method (in scratch.go) | Returns |
|---|---|---|
| `{{ $receiver }}` (via `$.QueryReceiver`) | `n.QueryReceiver()` | `string` |
| `{{ $builder }}` (via `$.QueryName`) | `n.QueryName()` | `string` |
| `{{ $.Package }}` | `n.Package()` | `string` |
| `{{ $.Config.Package }}` | `g.Config.Package` | `string` |

These are set inside `query.tmpl`:

```
{{ $builder := $.QueryName }}
{{ $receiver := $.QueryReceiver }}
{{ $pkg := base $.Config.Package }}
```

`{{ $.Package }}` (`n.Package()`) returns the entity's Go package name (e.g. `"user"`), used for Go code references like `user.OrderOption`.

`{{ $.Config.Package }}` (`g.Config.Package`) returns the full Go import path (e.g. `"ent-template-tutorial/ent"`). It's wrapped with `base` to produce just `"ent"` for error message prefixes and import hints.

So when you type `n.` or `g.` in scratch.go, you can explore the same values that `$receiver`, `$builder`, and `$.Package` hold in the template — just with different Go names.

### Faster alternative: `go doc`

If creating a throwaway file feels clunky, check the struct definitions inside
Neovim (floating terminal) without creating any files:

```
go doc entgo.io/ent/entc/gen.Graph
go doc entgo.io/ent/entc/gen.Type
go doc entgo.io/ent/entc/gen.Field
go doc entgo.io/ent/entc/gen.Edge
```

Template hierarchy to keep in mind:
- **`*gen.Graph`** — the whole schema graph; `$.Nodes` is `[]*gen.Type`.
- **`*gen.Type`** — one entity (e.g. `User`); holds `Name`, `Fields`, `Edges`,
  `ID`, plus helpers like `Receiver()`, `ClientName()`, `Table()`.
- **`*gen.Field`** — one field (e.g. `age`, `email`); holds `Name`, `Type`,
  `Optional`, `Default`, `Comment()`.
- **`*gen.Edge`** — one relationship (e.g. `posts`, `author`); holds `Name`,
  `Type.Name`, `Optional`, `Unique`, `Comment()`.

### Template comments

Go's `text/template` uses `{{ /* ... */ }}` for comments. Comments produce no
output in the generated file, but the newlines around them are preserved — so
an untrimmed comment can leave unwanted blank lines:

| Template syntax | Whitespace trim | Effect on output |
|---|---|---|
| `{{ /* comment */ }}` | none | Blank line where the comment tag was |
| `{{- /* comment */ -}}` | both sides | No blank line (whitespace eaten) |
| `// comment` | n/a | `// comment` appears in output (Go source comment inside a code block) |

Use `{{- /* ... */ -}}` (with trim markers) for template comments that you
don't want to leave blank lines in the generated code. This is why
`ent/extension/templates/query.tmpl` uses `{{- /* ... */ -}}` for its
comments, including the
`{{/* CUSTOM METHODS - Added by template override */}}` marker.

---

## Step 2 Generate default Ent code (see what Ent produces)

First, generate code **without** any custom templates so you can see Ent's
default output.

The schemas live in `ent/schema/`:

- `ent/schema/user.go` — `User` with `email`, `name`, `age`, and a `posts` edge
- `ent/schema/post.go` — `Post` with `title`, `content`, `published`, and an `author` edge

Run codegen with the extension (it's already enabled in `cmd/generate/main.go`):

```bash
make generate
```

Ent creates files under `ent/`:
- `ent/user.go`, `ent/post.go` — entity structs
- `ent/user_query.go`, `ent/post_query.go` — query builders
- `ent/user_create.go`, `ent/user_delete.go`, `ent/user_update.go` — mutation builders
- `ent/post_create.go`, `ent/post_delete.go`, `ent/post_update.go` — mutation builders
- `ent/client.go`, `ent/ent.go`, `ent/mutation.go`, `ent/tx.go`, `ent/runtime.go`
- `ent/predicate/`, `ent/hook/`, `ent/migrate/`, `ent/runtime/`, `ent/enttest/`

Open `ent/user_query.go` and `ent/user_create.go` to see the default methods
(`Where`, `Limit`, `First`, `All`, `Save`, `SetEmail`, etc.).

> **Key insight:** Ent's codegen is just Go `text/template` rendering. The
> templates are hard-coded inside the `entgo/ent` package (see "Where Ent's
> default templates live" below for the file listing). To customize them,
> you provide your own templates via an `entc.Extension`.

### Where Ent's default templates live

As noted in the Key insight above, Ent's default templates are hard-coded
inside the `entgo/ent` package. When you write an `entc.Extension` and return
templates from `Templates()`, you are replacing these built-in blocks. The default template files (v0.14.6) live at:

`entgo.io/ent/entc/gen/template/`

```
builder/
├── create.tmpl   # create builders (PostCreate, UserCreate)
├── delete.tmpl   # delete builders (PostDelete, PostDeleteOne, ...)
├── entql.tmpl    # EntQL filter support
├── mutation.tmpl # mutation builders (PostMutation, UserMutation)
├── query.tmpl    # query builders (PostQuery, UserQuery)
├── setter.tmpl   # field/edge setters
└── update.tmpl   # update builders (PostUpdate, PostUpdateOne, ...)
client.tmpl       # ent.Client
ent.tmpl          # entity structs (Post, User)
header.tmpl       # file header ("Code generated by ent, DO NOT EDIT.")
hook.tmpl         # hooks
import.tmpl       # import blocks
migrate/
├── migration.tmpl
└── ...
predicate.tmpl    # predicate builders
privacy/
├── ...
runtime.tmpl      # runtime helpers
tx.tmpl           # ent.Tx
where.tmpl        # where clauses
```

Some templates are shared across multiple files. In particular, `header.tmpl`
defines the `"header"` named block (`{{ define "header" }}`) that emits the
`"Code generated by ent, DO NOT EDIT."` file header, and it is included from
many other templates via `{{ template "header" $ }}` (e.g. `builder/query.tmpl`,
`client.tmpl`, `ent.tmpl`, `runtime.tmpl`, ...).

When you override a block like `"query"` entirely, your replacement template
needs to include `{{ template "header" $ }}` itself if you want that header
line in your generated output. This is another reason to **copy Ent's default
template first** rather than writing from scratch.

The most important one for this tutorial is
`builder/query.tmpl` — it's the template that `TemplateExtension` overrides
in `ent/extension/template_extension.go`. When overriding a block, you must
reproduce **every** method Ent's generated code and runtime depend on
(e.g. `Where`, `Limit`, `First`, `All`, `Only`, `IDs`, `Count`, `Exist`,
`Clone`, `GroupBy`, `Select`, `prepareQuery`, ...), because `Templates()`
**replaces** Ent's defaults entirely rather than extending them.

You can find these files in the module cache after `go mod download`:

```
$(go env GOMODCACHE)/entgo.io/ent@v0.14.6/entc/gen/template/
```

Or browse them online:
https://github.com/ent/ent/tree/v0.14.6/entc/gen/template

---

## Step 3 The `entc.Extension` interface

Open `ent/extension/template_extension.go`:

```go
type TemplateExtension struct {
    entc.DefaultExtension
}

func (TemplateExtension) Name() string {
    return "template-extension"
}

func (TemplateExtension) Templates() []*gen.Template {
    q := gen.NewTemplate("query")
    gen.MustParse(q.Parse(queryTMpl))
    return []*gen.Template{q}
}

//go:embed templates/query.tmpl
var queryTMpl string
```

**What's happening:**

1. `TemplateExtension` embeds `entc.DefaultExtension` so you only override the
   methods you care about.
2. `Templates()` returns a list of `gen.Template` values. Each one tells Ent:
   - `Name: "query"` — override the template block named `"query"`
   - `Data:` — the parsed Go template text (loaded from `templates/query.tmpl`)
3. `//go:embed` reads the template text from `ent/extension/templates/query.tmpl`
   at compile time (avoids Go raw string literal conflicts with backticks in the template).

When Ent runs codegen, it looks for templates named `"query"` and `"mutation"`.
Your extension replaces Ent's built-in `"query"` block with yours.

> **The template name is not arbitrary.** `"query"` must match Ent's internal
> template registry key — it is the same name Ent uses for its built-in
> `builder/query.tmpl`. It must match in **two places**:
> 1. `gen.NewTemplate("query")` in `template_extension.go`
> 2. `{{ define "query" }}` inside `templates/query.tmpl`
> If you rename either one (or they don't match), Ent ignores your template
> entirely — there is no error, it just silently falls back to Ent's default.

Register it in `cmd/generate/main.go`:

```go
opts := []entc.Option{
    entc.Extensions(extension.TemplateExtension{}),
}
```

---

## Step 4 Generate code with your custom templates

The file `ent/extension/templates/query.tmpl` is our customization of Ent's
default `builder/query.tmpl`. It was created by copying Ent's default template
(from `entgo.io/ent/entc/gen/template/builder/query.tmpl`, available via
`make templates` or in your module cache) and appending our custom methods
(`Published()` and `ByTitle()`) at the bottom. See Step 7 for the full anatomy
of this template.

To find where the custom methods begin in `ent/extension/templates/query.tmpl`, look for the marker line:

```
{{/* CUSTOM METHODS - Added by template override */}}
```

Everything after that line is custom code added by the template override; everything before it is Ent's default `query.tmpl` verbatim.

```bash
make generate
```

Now open the generated files:

- `ent/post_query.go` — you'll see `Published()` and `ByTitle()` methods at the bottom (Post has `published` and `title` fields)
- `ent/user_query.go` — these methods are **not** generated for User (User has neither field)

Verify it compiles:

```bash
make build
```

If it compiles, you have a working template override!

---

## Step 5 Understanding the template data model

Inside your templates, `.` (the dot) is an `*gen.Type` — Ent's in-memory
representation of a schema node. The most useful fields:

| Field | Meaning |
|-------|---------|
| `$.Name` | Entity name, e.g. `"User"`, `"Post"` |
| `$.Fields` | List of `gen.Field` — one per schema field |
| `$.Edges` | List of `gen.Edge` — one per schema edge |
| `$.QueryName` | Generated query builder name, e.g. `"UserQuery"` |
| `$.MutationName` | Generated mutation builder name, e.g. `"UserMutation"` |
| `$.Receiver` | Receiver variable name, e.g. `"_q"` |
| `$.Config.Package` | Go package name, e.g. `"ent"` |
| `$.Storage` | Dialect storage info (e.g. `"sql"` for SQLite) |
| `$.HasOneFieldID` | Whether the entity has an ID field |

Each `gen.Field` has: `.Name`, `.Type`, `.Constant`, `.BuilderField`, etc.
Each `gen.Edge` has: `.Name`, `.Type`, `.QueryName`, `.ClientName`, `.EagerLoadField`, etc.

To see the full list of fields and methods available on `*gen.Type` (and `*gen.Field`, `*gen.Edge`), run:

```
go doc entgo.io/ent/entc/gen.Type
go doc entgo.io/ent/entc/gen.Field
go doc entgo.io/ent/entc/gen.Edge
```

This complements the `cmd/scratch/scratch.go` approach — `go doc` shows the declarations without writing any code.

---

## Step 6 Built-in template functions

Ent registers several functions in its template engine. Go's `text/template` also provides its own built-ins (e.g. `eq`, `print`, `printf`, `and`, `or`, `not`). The ones you'll use most:

| Function | Source | Example | Result |
|----------|--------|---------|--------|
| `eq` | Go | `{{ if eq $f.Name "published" }}` | true if values are equal |
| `print` | Go | `{{ print $e.Type.QueryName }}` | String concatenation |
| `pascal` | Ent | `{{ pascal "user_name" }}` | `UserName` |
| `upper` | Ent | `{{ upper "user" }}` | `USER` |
| `xtemplate` | Ent | `{{ xtemplate "dialect/sql/query" . }}` | Include a dialect sub-template |
| `hasTemplate` | Ent | `{{ if hasTemplate "x" }}` | Check if a template exists |
| `extend` | Ent | `{{ with extend $ "Imports" $.SiblingImports }}` | Merge import sets |
| `base` | Ent | `{{ base $.Config.Package }}` | Last path component of package |

Ent-registered functions come from `entgo.io/ent/entc/gen/func.go` (`Funcs` FuncMap). Go built-ins work in any `text/template` — they don't require Ent.

Example from the custom methods section:

```
{{- range $f := $.Fields }}
{{- if eq $f.Name "published" }}
func ({{ $receiver }} *{{ $builder }}) Published() *{{ $builder }} {
    return {{ $receiver }}.Where({{ $.Package }}.PublishedEQ(true))
}
{{- end }}
{{- end }}
```

This iterates over all fields and only emits `Published()` for entities that
have a `published` field (so `Post` gets it, `User` doesn't).

---

## Step 7 Anatomy of the complete template

The template file `ent/extension/templates/query.tmpl` contains:

1. **Ent's default `query.tmpl` verbatim** (lines 1–~490) — all standard methods:
   - `Where`, `Limit`, `Offset`, `Unique`, `Order`
   - `Query<EdgeName>()` edge traversal methods
   - `First`, `FirstX`, `FirstID`, `FirstIDX`
   - `Only`, `OnlyX`, `OnlyID`, `OnlyIDX`
   - `All`, `AllX`, `IDs`, `IDsX`
   - `Count`, `CountX`
   - `Exist`, `ExistX`
   - `Clone`
   - `With<Edge>()` eager-loading methods
   - `GroupBy`, `Select`, `Aggregate`
   - `prepareQuery`
   - Dialect-specific templates via `xtemplate`

2. **Custom methods appended at the bottom** — `Published()` and `ByTitle()`

The `{{ define "query" }}` name is critical — Ent matches it against its
internal template registry. If you name it something else, Ent ignores it.

---

## Step 8 Complete compiling version

The template in `ent/extension/templates/query.tmpl` is Ent's **complete**
default `query.tmpl` (v0.14.6) with two custom methods appended:

```go
// Published — only for entities with a "published" field
func (_q *PostQuery) Published() *PostQuery {
    return _q.Where(post.PublishedEQ(true))
}

// ByTitle — only for entities with a "title" field
func (_q *PostQuery) ByTitle(query string) *PostQuery {
    return _q.Where(post.TitleContains(query))
}
```

**Key lessons:**

1. **Copy Ent's default first.** Don't write a query template from scratch —
   start from Ent's default `query.tmpl` in `entgo/ent/entc/gen/template/builder/query.tmpl`
   and add your methods at the bottom.

2. **Predicate names don't have entity prefixes.** Ent generates
   `post.PublishedEQ(true)`, not `post.POSTPublishedEQ(true)`.

3. **Make methods field-conditional.** Use `{{ range $f := $.Fields }}`
   with `{{ if eq $f.Name "published" }}` so methods only appear on entities
   that have the required field.

4. **The `{{ end }}` at the end of `{{ define "query" }}` must close properly.**
   If your template has unbalanced blocks, codegen will panic with "unexpected EOF".

---

## Mutations create, update and delete

So far this tutorial has focused on **reading** data (query builders) and
**generating documentation** (a custom `.tmpl` rendered against `*gen.Graph`).
But an app that can only read isn't very useful — you need to **write** data too.

That's where mutations come in. Ent generates a typed mutation builder per entity
(`PostMutation`, `UserMutation`) with `Set<Field>`/`Reset<Field>`/`Old<Field>`
field methods, `Set<Edge>`/`Clear<Edge>` edge methods, and validation inside
`check()` (run automatically by `Save`). Just like queries, these are produced
by Ent's codegen templates — so the same template principles apply.

The `cmd/demo/main.go` program demonstrates the generated mutation builders
(in addition to the custom query methods from the template override):

| Operation | Builder | Example |
|-----------|---------|---------|
| Create one | `Client.Post.Create()` / `Client.User.Create()` | `.SetTitle(...).SetAuthorID(u.ID).Save(ctx)` |
| Update one | `Client.Post.UpdateOneID(id)` / `Client.User.UpdateOneID(id)` | `.SetPublished(true).Save(ctx)` |
| Update field numerically | `UserUpdate.AddAge(n)` | `.AddAge(1).Save(ctx)` |
| Update bulk | `Client.Post.Update().Where(...)` | `.Where(post.PublishedEQ(false)).SetPublished(true).Save(ctx)` |
| Delete one | `Client.Post.DeleteOneID(id)` / `.Exec(ctx)` | `client.Post.DeleteOneID(tmp.ID).Exec(ctx)` |
| Delete bulk | `Client.Post.Delete().Where(...)` | `.Where(post.TitleContains("Deleted")).Exec(ctx)` |

Mutation methods use Ent's defaults and are **not** overridden by the tutorial's
template extension. To inject custom mutation methods, override the `"mutation"`
template block in `ent/extension/template_extension.go` the same way the `"query"`
block is overridden — but note you must reproduce every method the runtime
depends on, since `Templates()` replaces Ent's defaults entirely.

---

## Project structure

```
ent-template-tutorial/
├── go.mod                  # Ent v0.14.6 + sqlite3 driver
├── go.sum
├── Makefile                # make generate, make docs, make run, make fmt, make clean
├── README.md               # this file
├── .gitignore              # Ignores generated ent/ code and ent.db
├── docs/
│   └── schema.md           # Generated Markdown schema docs (`make docs`)
├── cmd/
│   ├── generate/main.go    # Codegen entry point (runs entc.Generate with extension)
│   ├── generate-docs/main.go   # Renders docs.tmpl → docs/schema.md
│   └── demo/main.go        # Example program using the generated code (CRUD)
└── ent/
    ├── schema/
    │   ├── user.go         # User schema (email, name, age, posts edge)
    │   └── post.go         # Post schema (title, content, published, author edge)
    └── extension/
        ├── template_extension.go   # entc.Extension with custom query template
        └── templates/
            ├── query.tmpl          # Complete query template (Ent default + custom methods)
            └── docs.tmpl           # Markdown schema-docs template
```

---

## Commands

```bash
make deps      # Download Go modules
make generate  # Run Ent codegen with custom templates
make docs      # Generate Markdown schema docs from Ent schemas
make build     # Build all packages (verifies generated code compiles)
make run       # Generate + run the demo
make fmt       # Format Go source
make clean     # Remove generated ent/ code (keeps schema/ and extension/)
```

---

## Further reading

- [Ent Code Generation](https://entgo.io/docs/codegen)
- [Ent Template Overrides](https://entgo.io/docs/template-overrides)
- [Ent Extensions](https://entgo.io/docs/extensions)
