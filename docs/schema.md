
# Database Schema Documentation

Generated from the Ent schemas in `ent/schema/`. Regenerate with `make docs`
after changing a schema. Descriptions come from `.Comment("...")` on schema
fields and edges.


## Post

Table: `posts` · ID field: `id`

### Fields

| Field | Type | Optional | Default | Comment |
| :--- | :--- | :--- | :--- | :--- |
| `title` | `string` | false | false | Post title |
| `content` | `string` | false | false | Post content |
| `published` | `bool` | false | true | Whether the post is published |


### Edges

| Edge | Target | Optional | Unique | Comment |
| :--- | :--- | :--- | :--- | :--- |
| `author` | `User` | false | true | Author of the post |


---


## User

Table: `users` · ID field: `id`

### Fields

| Field | Type | Optional | Default | Comment |
| :--- | :--- | :--- | :--- | :--- |
| `email` | `string` | false | false | User's email address |
| `name` | `string` | false | false | User's display name |
| `age` | `int` | true | false | User's age |


### Edges

| Edge | Target | Optional | Unique | Comment |
| :--- | :--- | :--- | :--- | :--- |
| `posts` | `Post` | true | false | Posts authored by this user |


---


