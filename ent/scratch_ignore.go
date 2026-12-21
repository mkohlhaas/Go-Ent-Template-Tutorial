//go:build ignore

// Package ent

// Scratch file for prototyping ent template expressions with full gopls type
// intelligence. gopls treats `$` as `any` inside .tmpl files, so it cannot
// suggest fields/methods on *gen.Graph, *gen.Type, *gen.Field or *gen.Edge.
// Writing a dummy function here lets you type g./n./f. and explore the
// available members, then copy the expressions into your .tmpl file.
//
// This file is build-ignored (//go:build ignore) so it is NOT compiled as part
// of the ent package and does not pull codegen dependencies into runtime code.
// Keep it as a reusable scratchpad for template authoring.
package ent

import "entgo.io/ent/entc/gen"

func _(g *gen.Graph, n *gen.Type, f *gen.Field) {
	// Uncomment and type "g.", "n." or "f." below to trigger gopls
	// autocomplete and explore all available fields & methods.
	// g.
	// n.
	// f.

	// The references below compile and confirm the member names:
	_ = g.Nodes      // []*gen.Type
	_ = n.Name       // string
	_ = n.Fields     // []*gen.Field
	_ = n.Edges      // []*gen.Edge
	_ = n.Receiver() // string
	_ = f.Name       // string
	_ = f.Type       // *field.TypeInfo
	_ = f.Comment()  // string
}
