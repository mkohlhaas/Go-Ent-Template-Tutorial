// Package main — standalone scratch file for prototyping ent template
// expressions with full gopls type intelligence.
//
// gopls treats `$` as `any` inside .tmpl files, so it cannot suggest
// fields/methods on *gen.Graph, *gen.Type, *gen.Field or *gen.Edge. Writing a
// dummy function here lets you type g./n./f. and explore all available
// members, then copy the expressions into your .tmpl file.
//
// Because this is package main in its own directory, gopls treats it as a
// standalone package (no "no packages found" warning) and it does not pollute
// the ent package build. Run `go run ./cmd/scratch` to typecheck it.

package main

import "entgo.io/ent/entc/gen"

func main() {}

func _(g *gen.Graph, n *gen.Type, f *gen.Field) {
	// Uncomment and type "g.", "n." or "f." below to trigger gopls
	// autocomplete and explore all available fields & methods.
	// g.
	// n.
	// f.

	// The references below compile and confirm the member names:
	// graph
	_ = g.Nodes // []*gen.Type

	// node
	_ = n.Name   // string
	_ = n.Fields // []*gen.Field
	_ = n.Edges  // []*gen.Edge

	// field
	_ = f.Name // string
	_ = f.Type // *field.TypeInfo

	// Zero-arg exported methods (e.g. Receiver(), Comment(), HasOneFieldID())
	// are callable in .tmpl files too — write them without parens:
	// {{ $n.Receiver }}, {{ $f.Comment }}, {{ $n.HasOneFieldID }}.
	// Any return type works (string, bool, slice, ...), not just string.
	_ = n.Receiver() // string -> tmpl: {{ $n.Receiver }}
	_ = f.Comment()  // string -> tmpl: {{ $f.Comment }}
}
