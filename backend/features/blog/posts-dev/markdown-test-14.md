---
title: Markdown test 14
date: 2026-11-22
summary: Test post 14 of 40, using every Markdown element the blog should style, with lorem ipsum and an image.
---

# Heading 1

Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor
incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis
nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu
fugiat nulla pariatur.

## Heading 2

A paragraph with **bold**, _italic_, **_bold italic_**, `inline code` and a
[link](https://czubinski.dev). Excepteur sint occaecat cupidatat non proident,
sunt in culpa qui officia deserunt mollit anim id est laborum. Sed ut
perspiciatis unde omnis iste natus error sit voluptatem accusantium doloremque
laudantium, totam rem aperiam.

![A blank page with Lorem ipsum text](assets/lorem-page.webp)

Eaque ipsa quae ab illo inventore veritatis et quasi architecto beatae vitae
dicta sunt explicabo. Nemo enim ipsam voluptatem quia voluptas sit aspernatur
aut odit aut fugit, sed quia consequuntur magni dolores eos qui ratione
voluptatem sequi nesciunt.

### Heading 3

> A quote, to check how block quotes look. Neque porro quisquam est, qui
> dolorem ipsum quia dolor sit amet, consectetur, adipisci velit.
>
> A second paragraph in the same quote, with **bold** and `code`.

Ut enim ad minima veniam, quis nostrum exercitationem ullam corporis suscipit
laboriosam, nisi ut aliquid ex ea commodi consequatur.

#### Heading 4

1. An ordered list
2. with a longer item: quis autem vel eum iure reprehenderit qui in ea
   voluptate velit esse quam nihil molestiae consequatur
3. and a nested list:
   1. first nested item
   2. second nested item

- An unordered list
- with an item holding `inline code`
- and a nested list:
  - vel illum qui dolorem
  - eum fugiat quo voluptas nulla pariatur

## Code

A Go block:

```go
func main() {
	fmt.Println("Hello from a code block")
}
```

A shell block with a line long enough to scroll sideways on a phone:

```sh
docker compose exec api ./tmp/api refresh && curl -s http://localhost:5173/api/projects | jq '.[] | {id, title, image}'
```

At vero eos et accusamus et iusto odio dignissimos ducimus qui blanditiis
praesentium voluptatum deleniti atque corrupti quos dolores et quas molestias
excepturi sint occaecati cupiditate non provident.

---

A paragraph after a horizontal rule. Similique sunt in culpa qui officia
deserunt mollitia animi, id est laborum et dolorum fuga.

Et harum quidem rerum facilis est et expedita distinctio. Nam libero tempore,
cum soluta nobis est eligendi optio cumque nihil impedit quo minus id quod
maxime placeat facere possimus, omnis voluptas assumenda est, omnis dolor
repellendus.

## The end

Temporibus autem quibusdam et aut officiis debitis aut rerum necessitatibus
saepe eveniet ut et voluptates repudiandae sint et molestiae non recusandae.
Itaque earum rerum hic tenetur a sapiente delectus.
