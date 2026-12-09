# ISBNLab Go client

The official Go client for the [ISBNLab book metadata API](https://www.isbnlab.com/api-information). Look up a book by ISBN and get its title, authors, publishers, series, BISAC genres, formats, page count, description and every other edition, from a catalog of more than 100 million editions. It also validates and converts ISBN-10, ISBN-13, EAN and Amazon ASIN.

## Install

```bash
go get github.com/isbnlab/isbnlab-go
```

Go 1.21 or later. No dependencies outside the standard library.

## Get an API token

[Create a free ISBNLab account](https://www.isbnlab.com/register) and copy your API token from your profile. The Free plan includes 1,000 calls a day; see [pricing](https://www.isbnlab.com/pricing) for more.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	isbnlab "github.com/isbnlab/isbnlab-go"
)

func main() {
	client := isbnlab.NewAPIClient(isbnlab.NewConfiguration())
	ctx := context.WithValue(context.Background(), isbnlab.ContextAccessToken, os.Getenv("ISBNLAB_API_TOKEN"))

	book, _, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(book.GetTitle())                // The Gathering Storm
	fmt.Println(book.GetAuthors()[0].GetName()) // Robert Jordan
	fmt.Println(book.GetPublishDate().Year())

	fmt.Println(book.GetOtherEditionsCount(), "other editions")
}
```

The token travels in the request's `context.Context` (`isbnlab.ContextAccessToken`) and is sent as `Authorization: Bearer <token>`. Create the context once and reuse it; add a deadline with `context.WithTimeout` as usual.

### Empty fields

Many fields are empty for some books, so every field is nullable:

- `book.GetTitle()` returns the value, or the zero value (`""`, `0`, a zero `time.Time`) when the field is null.
- `book.GetTitleOk()` returns a pointer, which is `nil` when the field is null.

```go
if ratings, _ := book.GetRatingsOk(); ratings != nil {
	if summary, _ := ratings.GetSummaryOk(); summary != nil {
		fmt.Println(summary.GetAverage(), summary.GetCount())
	}
}
```

### Linked records

Linked records carry ids you can look up directly. Author, publisher, subject and genre lookups need a Standard or Pro plan:

```go
author, _, err := client.AuthorsAPI.GetAuthor(ctx, "123").Execute()
if err != nil {
	log.Fatal(err)
}
fmt.Println(author.GetBio())
```

### Several books at once

`GetBooksByIsbns` looks up several ISBN-10s or ISBN-13s in one request: up to 25 on Standard, 100 on Pro and 500 on Business. Each ISBN counts as one call toward your daily limit.

```go
request := isbnlab.NewBookBatchRequest([]string{"9780765302304", "0-7653-1756-7"})
found, _, err := client.BooksAPI.GetBooksByIsbns(ctx).BookBatchRequest(*request).Execute()
if err != nil {
	log.Fatal(err)
}
for _, book := range found {
	fmt.Println(book.GetIsbn13(), book.GetTitle())
}
```

The books come back in the order asked, once each, and an ISBN the catalog lacks is left out, so match results by ISBN rather than by position. One invalid ISBN, or more ISBNs than your plan allows, refuses the whole request with a 400; the Free plan gets a 403.

`otherEditions` is empty in a batch unless the request includes it (`SetInclude([]string{"otherEditions"})`), which needs Pro or above; `otherEditionsCount` is always set. With it, a large batch of popular books can run to tens of megabytes.

### Fields that depend on your plan

A book lookup lists the other editions (`GetOtherEditions()`, `GetPreviousEdition()`, `GetNextEdition()`) on the Pro plan. On the Free and Standard plans those fields are empty, `GetOtherEditionsCount()` still gives the number of other editions, and two response headers name what was left out: `X-Plan-Restricted-Fields` lists the fields and `X-Plan-Upgrade` links to the plans. `isbnlab.IsRestricted`, `isbnlab.RestrictedFields` and `isbnlab.UpgradeURL` read them from the `*http.Response`:

```go
book, response, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
if err != nil {
	log.Fatal(err)
}
if isbnlab.IsRestricted(response, "otherEditions") {
	fmt.Println(book.GetOtherEditionsCount(), "other editions; see", isbnlab.UpgradeURL(response))
} else {
	for _, edition := range book.GetOtherEditions() {
		fmt.Println(edition.GetIsbn13(), edition.GetTitle())
	}
}
```

`isbnlab.RestrictedFields(response)` returns every field that was left out, for example `[otherEditions previousEdition nextEdition]`, or `nil` when the response is complete.

A cover lookup (Standard or Pro) gives each cover image's URL in `GetCovers()`, and in `GetSizes()` the same image 200, 400 and 800 pixels wide (`GetW200()`, `GetW400()`, `GetW800()`); a width is `""` when that size is not available.

```go
cover, _, err := client.BooksAPI.GetBookCoverByIsbn(ctx, "9780765302304").Execute()
if err != nil {
	log.Fatal(err)
}
fmt.Println(cover.GetSizes()[0].GetW400()) // https://covers.isbnlab.com/w400/9780765302304.jpg
```

## Errors

Any response other than 2xx returns an error of type `*isbnlab.GenericOpenAPIError`. The HTTP status is on the `*http.Response` returned next to it, and `isbnlab.ErrorDetail(err)` gives the API's explanation:

```go
_, response, err := client.BooksAPI.GetBookByIsbn(ctx, "9780000000000").Execute()
if err != nil {
	switch {
	case response != nil && response.StatusCode == 404:
		fmt.Println("Not in the catalog")
	case response != nil && response.StatusCode == 429:
		fmt.Println("Daily limit reached:", isbnlab.ErrorDetail(err))
	case response != nil && response.StatusCode == 403:
		fmt.Println("Your plan does not include this endpoint:", isbnlab.ErrorDetail(err))
	default:
		log.Fatal(err)
	}
}
```

`response` is `nil` when the request never got an answer (for example a network error).

## What you can call

| Service | Method | Plan |
|---|---|---|
| `BooksAPI` | `GetBookByIsbn`, `GetBookByAsin`, `GetBookById` | Free |
| `IsbnAPI` | `ParseIsbn`, `Isbn10ToIsbn13`, `Isbn13ToIsbn10`, `IsbnToEan`, `EanToIsbn`, `IsbnToAsin`, `AsinToIsbn` | Free |
| `BooksAPI` | `GetBookCoverByIsbn`, `GetBookCoverByAsin` | Standard |
| `BooksAPI` | `GetBooksByIsbns`: up to 25 ISBNs on Standard, 100 on Pro, 500 on Business | Standard |
| `AuthorsAPI` | `GetAuthor`, `FindAuthor` | Standard |
| `PublishersAPI` | `GetPublisher`, `FindPublisher`, `GetPublishersByPrefix`: a registrant prefix with or without hyphens (`978-0-7653`, `97807653`) or a whole ISBN; each publisher's `prefix` is the one matched | Standard |
| `SubjectsAPI` | `GetSubject`, `FindSubject` | Standard |
| `GenresAPI` | `GetGenre`, `FindGenre` (name or BISAC code) | Standard |
| `BooksAPI` | `SearchBooks(ctx, query).Limit(10).Page(1).MaxResults(100)`: up to 10 books a page, as short records (id, ISBNs, work ID, title, authors, covers, link; other fields nil); get full books with `GetBookByIsbn` or `GetBooksByIsbns` | Pro |
| `BooksAPI` | `GetEditionsByIsbn`, `GetEditionsByAsin` | Pro |

The `Find...` methods return the one best match (the record with the most editions), with its `Id`, so it can be followed to the `Get...` method of the same type.

Each method returns a request builder; call `.Execute()` to send it. It returns the result, the `*http.Response` (with the rate-limit headers, such as `X-RateLimit-Remaining`) and an error.

Reference for every method and model: [docs/](docs/). Field-by-field documentation: [API documentation](https://www.isbnlab.com/api-information).

## Development

The `api_*.go`, `model_*.go`, `client.go`, `configuration.go`, `response.go` and `utils.go` files and `docs/` are generated from the API's [OpenAPI document](https://www.isbnlab.com/api/docs.jsonopenapi) with [OpenAPI Generator](https://openapi-generator.tech/), so changes to them are made in the generator and arrive with the next release; please open an issue rather than a pull request for those files. `README.md`, `CHANGELOG.md`, `errors.go`, `plan.go`, `go.mod` and the tests are maintained by hand; `example_test.go` holds this README's examples, so `go test` checks they compile.

```bash
go vet ./...
go test ./...
```

## License

MIT. Maintained by [ISBNLab](https://www.isbnlab.com/), the book metadata API.
