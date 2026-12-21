# Ent Template Tutorial — Step by Step

A hands-on learning project for **Ent v0.14.6 codegen templates**.

This project teaches you how Ent's code generation template system works, how to
override Ent's default `query.tmpl`, and how to inject your own custom methods
into the generated query builders. By the end, you'll have a version that
**actually compiles and runs**.

---

## What you'll learn

| Step | Topic |
|------|-------|
| 1 | How Ent generates code from schemas |
| 2 | What the default generated code looks like |
| 3 | The `entc.Extension` interface |
| 4 | Overriding Ent's `query` template block |
| 5 | Template data model (what `.` gives you) |
| 6 | Built-in template functions |
| 7 | **Complete compiling version** — Ent's default template + custom methods |
| 8 | Project structure and commands |

---

## ⚠️ Important: template replacement, not extension

In Ent v0.14.6, `entc.Extension.Templates()` **replaces** entire template blocks —
it does not extend them. When you override the `"query"` template, you replace
Ent's default `query.tmpl` entirely. Your template must reproduce **every
method** that Ent's generated code and runtime depend on (e.g. `Where`, `Limit`,
`First`, `All`, `Only`, `IDs`, `Count`, `Exist`, `Clone`, `GroupBy`, `Select`,
`prepareQuery`, etc.).

Ent v0.15+ introduces `query/extra` and `mutation/extra` template blocks that
let you inject methods without replacing the entire block, but **those are not
available in v0.14.6**.

---

## Prerequisites

- Go 1.27.5+
- Internet access for `go mod download`

---

## Step 1 — Generate default Ent code (see what Ent produces)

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
- `ent/user_mutation.go`, `ent/post_mutation.go` — mutation builders
- `ent/client.go`, `ent/ent.go`, `ent/mutation.go`, `ent/tx.go`, `ent/runtime.go`
- `ent/predicate/`, `ent/hook/`, `ent/migrate/`, `ent/runtime/`, `ent/enttest/`

Open `ent/user_query.go` and `ent/user_mutation.go` to see the default methods
(`Where`, `Limit`, `First`, `All`, `Save`, `SetEmail`, etc.).

> **Key insight:** Ent's codegen is just Go `text/template` rendering. The
> templates are hard-coded inside the `entgo/ent` package. To customize them,
> you provide your own templates via an `entc.Extension`.

---

## Step 2 — The `entc.Extension` interface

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

Register it in `cmd/generate/main.go`:

```go
opts := []entc.Option{
    entc.Extensions(extension.TemplateExtension{}),
}
```

---

## Step 3 — Generate code with your custom templates

```bash
make generate
```

Now open the generated files:

- `ent/post_query.go` — you'll see `Published()` and `ByTitle()` methods at the bottom (Post has `published` and `title` fields)
- `ent/user_query.go` — these methods are **not** generated for User (User has neither field)

Verify it compiles:

```bash
go build ./...
```

If it compiles, you have a working template override!

---

## Step 4 — Understanding the template data model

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

---

## Step 5 — Built-in template functions

Ent registers several functions in its template engine. The ones you'll use most:

| Function | Example | Result |
|----------|---------|--------|
| `pascal` | `{{ pascal "user_name" }}` | `UserName` |
| `upper` | `{{ upper "user" }}` | `USER` |
| `eq` | `{{ if eq $f.Name "published" }}` | true if values are equal |
| `xtemplate` | `{{ xtemplate "dialect/sql/query" . }}` | Include a dialect sub-template |
| `hasTemplate` | `{{ if hasTemplate "x" }}` | Check if a template exists |
| `extend` | `{{ with extend $ "Imports" $.SiblingImports }}` | Merge import sets |
| `base` | `{{ base $.Config.Package }}` | Last path component of package |
| `print` | `{{ print $e.Type.QueryName }}` | String concatenation |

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

## Step 6 — Anatomy of the complete template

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

## Step 7 — Complete compiling version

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

## Project structure

```
ent-template-tutorial/
├── go.mod                  # Ent v0.14.6 + sqlite3 driver
├── go.sum
├── Makefile                # make generate, make clean, make run, make fmt
├── README.md               # this file
├── .gitignore              # Ignores generated ent/ code and ent.db
├── cmd/
│   ├── generate/main.go    # Codegen entry point (runs entc.Generate with extension)
│   └── demo/main.go        # Example program using the generated code
└── ent/
    ├── schema/
    │   ├── user.go         # User schema (email, name, age, posts edge)
    │   └── post.go         # Post schema (title, content, published, author edge)
    └── extension/
        ├── template_extension.go   # entc.Extension with custom query template
        └── templates/
            └── query.tmpl          # Complete query template (Ent default + custom methods)
```

---

## Commands

```bash
make deps      # Download Go modules
make generate  # Run Ent codegen with custom templates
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
- Ent source templates: `entgo/ent/entc/gen/templates/` in the [entgo/ent](https://github.com/ent/ent) repository
  (look at `entc/gen/template/builder/query.tmpl` for the v0.14.6 default)
