package main

import (
	"context"
	"fmt"
	"log"

	"ent-template-tutorial/ent"
	"ent-template-tutorial/ent/post"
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

	// --- Create ---
	u, err := client.User.Create().
		SetEmail("alice@example.com").
		SetName("Alice").
		SetAge(30).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating user: %v", err)
	}
	fmt.Printf("Created user: %s (ID: %d, age: %d)\n", u.Name, u.ID, u.Age)

	p, err := client.Post.Create().
		SetTitle("Hello Ent").
		SetContent("Learning Ent templates").
		SetPublished(true).
		SetAuthorID(u.ID).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating post: %v", err)
	}
	fmt.Printf("Created post: %s (published: %v)\n", p.Title, p.Published)

	draft, err := client.Post.Create().
		SetTitle("Draft Post").
		SetContent("Not yet published").
		SetPublished(false).
		SetAuthorID(u.ID).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating draft post: %v", err)
	}
	fmt.Printf("Created draft: %s (published: %v)\n", draft.Title, draft.Published)

	// --- Query (custom methods from the template override) ---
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

	// --- Update: single entity (UpdateOneID) ---
	updated, err := client.Post.UpdateOneID(draft.ID).
		SetPublished(true).
		SetContent("Now published").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed publishing draft: %v", err)
	}
	fmt.Printf("Published draft: %s (published: %v)\n", updated.Title, updated.Published)

	// --- Update: single entity with a numeric field (AddAge) ---
	older, err := client.User.UpdateOneID(u.ID).
		AddAge(1).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed aging user: %v", err)
	}
	fmt.Printf("User %s is now %d years old\n", older.Name, older.Age)

	// --- Update: bulk with Where ---
	tmp, err := client.Post.Create().
		SetTitle("Temp Post").
		SetContent("Temporary").
		SetPublished(false).
		SetAuthorID(u.ID).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating temp post: %v", err)
	}
	n, err := client.Post.Update().
		Where(post.PublishedEQ(false)).
		SetPublished(true).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed bulk-publishing posts: %v", err)
	}
	fmt.Printf("Bulk-published %d post(s)\n", n)

	allPosts, err := client.Post.Query().All(ctx)
	if err != nil {
		log.Fatalf("failed querying all posts: %v", err)
	}
	fmt.Printf("Total posts after publishing: %d\n", len(allPosts))

	// --- Delete: single entity (DeleteOneID) ---
	if err := client.Post.DeleteOneID(tmp.ID).Exec(ctx); err != nil {
		log.Fatalf("failed deleting temp post: %v", err)
	}
	fmt.Printf("Deleted post: %s\n", tmp.Title)

	// --- Delete: bulk with Where ---
	if _, err := client.Post.Create().
		SetTitle("To Be Deleted").
		SetContent("Temporary").
		SetPublished(false).
		SetAuthorID(u.ID).
		Save(ctx); err != nil {
		log.Fatalf("failed creating to-delete post: %v", err)
	}
	n, err = client.Post.Delete().
		Where(post.TitleContains("Deleted")).
		Exec(ctx)
	if err != nil {
		log.Fatalf("failed bulk-deleting posts: %v", err)
	}
	fmt.Printf("Bulk-deleted %d post(s)\n", n)

	final, err := client.Post.Query().All(ctx)
	if err != nil {
		log.Fatalf("failed querying final posts: %v", err)
	}
	fmt.Printf("Final post count: %d (expected 2: %q and %q)\n",
		len(final), "Hello Ent", "Draft Post")

	fmt.Println("\n=== Demo Complete ===")
	fmt.Println("Custom query methods (Published, ByTitle) come from the template override.")
	fmt.Println("Mutations (create, update, delete) use Ent's generated builders.")
}
