package extension

import (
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
var queryTMpl string
