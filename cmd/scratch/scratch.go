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

	// node — values that template variables like $receiver, $builder hold:
	//   {{ $receiver }} -> {{ $.QueryReceiver }} -> n.QueryReceiver()
	//   {{ $builder   }} -> {{ $.QueryName   }} -> n.QueryName()
	//   {{ $.Package  }} -> {{ $.Package     }} -> n.Package()          (entity pkg name, e.g. "user")
	//   {{ $.Config.Package }} -> g.Config.Package  (full import path, e.g. "ent-template-tutorial/ent")
	_ = n.QueryReceiver() // string -> tmpl: {{ $receiver }}
	_ = n.QueryName()     // string -> tmpl: {{ $builder }}
	_ = n.Package()       // string -> tmpl: {{ $.Package }}
	_ = g.Package         // string -> tmpl: {{ $.Config.Package }} ; Go type promotion (it's actually g.Config.Package)

	// field
	_ = f.Name // string
	_ = f.Type // *field.TypeInfo

	// Zero-arg exported methods (e.g. Receiver(), Comment(), HasOneFieldID())
	// are callable in .tmpl files too — write them without parens:
	// {{ $n.Receiver }}, {{ $f.Comment }}, {{ $n.HasOneFieldID }}.
	// Any return type works (string, bool, slice, ...), not just string.
	_ = n.Receiver() // string -> tmpl: {{ $n.Receiver }}
	_ = f.Comment()  // string -> tmpl: {{ $f.Comment }}

	// Exported methods that take arguments also work in .tmpl files.
	// Template syntax: pass args space-separated (no parens, no commas):
	//   {{ $n.HasAssoc "posts" }}        -> (*gen.Edge, bool)
	//   {{ $f.BasicType "ident" }}       -> (expr string)
	//   {{ $f.EnumName "some-enum" }}    -> string
	// Built-in template functions also take args:
	//   {{ eq $f.Name "published" }}     -> bool   (Go built-in, works in any text/template)
	//   {{ print "hello" "world" }}      -> string (Go built-in)
	//   {{ upper "user" }}               -> string (Ent-registered, requires Ent's FuncMap)
	//   {{ pascal "user_name" }}         -> string (Ent-registered)
	_, _ = n.HasAssoc("posts") // (*gen.Edge, bool) -> tmpl: {{ $n.HasAssoc "posts" }}
	_ = f.BasicType("ident")   // (expr string) -> tmpl: {{ $f.BasicType "ident" }}
	_ = f.EnumName("foo")      // string -> tmpl: {{ $f.EnumName "foo" }}
}
