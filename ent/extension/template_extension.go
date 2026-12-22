package extension

import (
	// _ "embed" enables the //go:embed directive below.
	_ "embed"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

// TemplateExtension overrides Ent's default query template
// to inject custom methods into the generated query builders.
type TemplateExtension struct {
	entc.DefaultExtension
}

// Name returns the extension name.
func (TemplateExtension) Name() string {
	return "template-extension"
}

// Templates returns the custom templates that override Ent's defaults.
// Only the "query" block is overridden. The "mutation" block is left to
// Ent's defaults because it is more complex (runs at graph level).
func (TemplateExtension) Templates() []*gen.Template {
	q := gen.NewTemplate("query")
	gen.MustParse(q.Parse(queryTMpl))
	return []*gen.Template{q}
}

//go:embed templates/query.tmpl
//
// queryTMpl holds the full text of templates/query.tmpl, embedded at compile
// time. //go:embed is used instead of a Go raw string literal because the
// template contains backticks (`` ` ``) which would conflict with raw string
// literal delimiters. Keeping the template in a separate .tmpl file also makes
// it easier to edit with syntax highlighting and to copy from Ent's default
// query.tmpl as a starting point.
var queryTMpl string
