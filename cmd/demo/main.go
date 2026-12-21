package main

import (
	"context"
	"fmt"
	"log"

	"ent-template-tutorial/ent"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	ctx := context.Background()

	// Use an in-memory SQLite database for the demo
	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		log.Fatalf("failed opening connection to sqlite: %v", err)
	}
	defer func() { _ = client.Close() }()

	// Run auto migration
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	fmt.Println("=== Ent Template Tutorial Demo ===")
	fmt.Println()

	// Create a user
	u, err := client.User.Create().
		SetEmail("alice@example.com").
		SetName("Alice").
		SetAge(30).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating user: %v", err)
	}
	fmt.Printf("Created user: %s (ID: %s)\n", u.Name, u.ID)

	// Create a post
	p, err := client.Post.Create().
		SetTitle("Hello Ent").
		SetContent("Learning Ent templates").
		SetPublished(true).
		SetAuthorID(u.ID).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating post: %v", err)
	}
	fmt.Printf("Created post: %s (ID: %s)\n", p.Title, p.ID)

	// Use custom query methods from the template override
	publishedPosts, err := client.Post.Query().Published().All(ctx)
	if err != nil {
		log.Fatalf("failed querying published posts: %v", err)
	}
	fmt.Printf("Published posts: %d\n", len(publishedPosts))

	postsByTitle, err := client.Post.Query().ByTitle("Hello").All(ctx)
	if err != nil {
		log.Fatalf("failed querying posts by title: %v", err)
	}
	fmt.Printf("Posts with 'Hello' in title: %d\n", len(postsByTitle))

	// Use custom mutation methods from the template override
	_, err = client.Post.Create().
		SetTitle("Draft Post").
		SetContent("Not yet published").
		SetAuthorID(u.ID).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating draft post: %v", err)
	}

	allPosts, err := client.Post.Query().All(ctx)
	if err != nil {
		log.Fatalf("failed querying all posts: %v", err)
	}
	fmt.Printf("Total posts: %d\n", len(allPosts))

	fmt.Println("\n=== Demo Complete ===")
	fmt.Println("Custom query methods (Published, ByTitle) come from the template override.")
	fmt.Println("Mutation methods use Ent's defaults (not overridden in this tutorial).")
}
