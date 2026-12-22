package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Post holds the schema definition for the Post entity.
type Post struct {
	ent.Schema
}

// Fields of the Post.
//
// Rule of thumb:
//   - Use field.String with MaxLen for short values that have a natural bound
//     (titles, names, emails, slugs). MaxLen sets the DB column size (VARCHAR
//     on Postgres) and adds a runtime length validator.
//   - Use field.Text for long, unbounded content (blog bodies, descriptions,
//     JSON blobs). It maps to TEXT on Postgres and has no length limit.
func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			NotEmpty().
			MaxLen(200).
			Comment("Post title"),

		field.Text("content").
			Comment("Post content"),

		field.Bool("published").
			Default(false).
			Comment("Whether the post is published"),
	}
}

// Edges of the Post.
func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("posts").
			Unique().
			Required().
			Comment("Author of the post"),
	}
}
