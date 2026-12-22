package main

import (
	"log"

	"ent-template-tutorial/ent/extension"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

func main() {
	opts := []entc.Option{
		entc.Extensions(extension.TemplateExtension{}),
	}

	if err := entc.Generate("../../ent/schema", &gen.Config{
		Target:  "../../ent",
		Package: "ent-template-tutorial/ent",
	}, opts...); err != nil {
		log.Fatalf("running ent codegen: %v", err)
	}
}
