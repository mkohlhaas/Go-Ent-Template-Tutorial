package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/template"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

func main() {
	// Directory containing the Ent schemas, relative to this command.
	schemaDir := "../../ent/schema"
	// Template to render the documentation.
	tmplFile := filepath.Join("..", "..", "ent", "extension", "templates", "docs.tmpl")
	// Output Markdown file, relative to the module root (this command runs
	// from cmd/generate-docs via the Makefile).
	outFile := "../../docs/schema.md"

	// Load the schema package and build the in-memory schema graph.
	// entc.LoadGraph is the same entry point used by `ent generate`; it parses
	// the schemas and returns a *gen.Graph with Nodes, Fields and Edges.
	//
	// Package is the Go import path of the generated ent package: the Go module
	// path from go.mod ("ent-template-tutorial") joined with the target
	// directory for generated code ("ent"). Generated code self-imports using
	// this path, so it must match <module>/<target-dir>.
	cfg := &gen.Config{
		Package: "ent-template-tutorial/ent",
	}
	g, err := entc.LoadGraph(schemaDir, cfg)
	if err != nil {
		log.Fatalf("loading schema graph: %v", err)
	}

	// Parse and execute the docs template against the graph.
	tmpl, err := template.ParseFiles(tmplFile)
	if err != nil {
		log.Fatalf("parsing docs template: %v", err)
	}

	// Execute the template block named "docs" — this must match the name
	// used in `{{ define "docs" }}` inside docs.tmpl. The graph `g` is passed
	// as the template data (the `.` in the template).
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "docs", g); err != nil {
		log.Fatalf("executing docs template: %v", err)
	}

	// Write the generated Markdown.
	if err := os.MkdirAll(filepath.Dir(outFile), 0o755); err != nil {
		log.Fatalf("creating docs directory: %v", err)
	}
	if err := os.WriteFile(outFile, buf.Bytes(), 0o644); err != nil {
		log.Fatalf("writing docs file: %v", err)
	}

	fmt.Printf("wrote %s (%d entities)\n", outFile, len(g.Nodes))
}
