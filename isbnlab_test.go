package isbnlab_test

// Each client method against a local test server: the request it sends and the
// typed result it returns. Fixtures in testdata/ are the example responses from
// the API documentation, in plain JSON. No test calls the real API.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"testing"

	isbnlab "github.com/isbnlab/isbnlab-go"
)

type recorded struct {
	method, path, query, auth, accept, contentType string
	body                                           []byte
}

// newClient returns a client whose requests go to a test server that answers
// every request with the given status and testdata file (or raw body).
func newClient(t *testing.T, status int, fixture, rawBody string) (*isbnlab.APIClient, context.Context, *recorded) {
	t.Helper()
	return newClientWithHeaders(t, status, fixture, rawBody, nil)
}

// newClientWithHeaders is newClient with extra response headers.
func newClientWithHeaders(t *testing.T, status int, fixture, rawBody string, headers map[string]string) (*isbnlab.APIClient, context.Context, *recorded) {
	t.Helper()
	body := []byte(rawBody)
	if fixture != "" {
		var err error
		if body, err = os.ReadFile("testdata/" + fixture); err != nil {
			t.Fatal(err)
		}
	}
	rec := &recorded{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.path, rec.query = r.URL.EscapedPath(), r.URL.RawQuery
		rec.auth, rec.accept = r.Header.Get("Authorization"), r.Header.Get("Accept")
		rec.method, rec.contentType = r.Method, r.Header.Get("Content-Type")
		rec.body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		for name, value := range headers {
			w.Header()[name] = []string{value}
		}
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)

	cfg := isbnlab.NewConfiguration()
	cfg.Servers = isbnlab.ServerConfigurations{{URL: server.URL}}
	ctx := context.WithValue(context.Background(), isbnlab.ContextAccessToken, "test-token")

	return isbnlab.NewAPIClient(cfg), ctx, rec
}

func expectRequest(t *testing.T, rec *recorded, path, query string) {
	t.Helper()
	if rec.path != path {
		t.Errorf("path = %q, want %q", rec.path, path)
	}
	if rec.query != query {
		t.Errorf("query = %q, want %q", rec.query, query)
	}
	if rec.auth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the bearer token", rec.auth)
	}
	if rec.accept != "application/json" {
		t.Errorf("Accept = %q, want application/json", rec.accept)
	}
}

func TestGetBookByIsbn(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "book.json", "")

	book, _, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/book/isbn/9780765302304", "")

	if got := book.GetTitle(); got != "The Gathering Storm" {
		t.Errorf("title = %q", got)
	}
	if got := book.GetId(); got != 15596406 {
		t.Errorf("id = %d", got)
	}
	if got := book.GetIsbn13(); got != "9780765302304" {
		t.Errorf("isbn13 = %q", got)
	}
	if len(book.Authors) == 0 || book.Authors[0].GetName() != "Robert Jordan" {
		t.Errorf("authors = %+v", book.Authors)
	}
	if date, ok := book.GetPublishDateOk(); !ok || date.Year() != 2009 {
		t.Errorf("publishDate = %v, %v", date, ok)
	}
	series, ok := book.GetSeriesOk()
	if !ok || series.GetNumber() != 12 || series.GetName() == "" {
		t.Errorf("series = %+v", series)
	}
	if len(book.GetOtherEditions()) == 0 || book.GetOtherEditions()[0].GetIsbn13() == "" {
		t.Error("no other editions")
	}
	if details, ok := book.GetIsbnModelOk(); !ok || details.GetIsbn10() != "0765302306" {
		t.Errorf("isbnModel = %+v", details)
	}
}

func TestOtherSeriesCarryTheirPreviousAndNextBook(t *testing.T) {
	client, ctx, _ := newClient(t, 200, "book.json", "")

	book, _, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	series := book.GetSeries()
	others := series.GetOtherSeries()
	if len(others) != 2 {
		t.Fatalf("otherSeries has %d entries, want 2", len(others))
	}
	previous := others[0].GetPreviousBook()
	if previous.GetIsbn13() != "9780312873073" || previous.GetNumber() != 17 {
		t.Errorf("previousBook = %+v", previous)
	}
	if next, set := others[0].GetNextBookOk(); !set || next != nil {
		t.Errorf("nextBook = %+v, %v, want an explicit null", next, set)
	}
	// Older records leave both out.
	if others[1].HasPreviousBook() || others[1].HasNextBook() {
		t.Error("the companion series should have no previousBook or nextBook")
	}
}

func TestGetBooksByIsbnsPostsTheIsbnsAndReturnsTheBooksFound(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "books-batch.json", "")

	isbns := []string{"9780765302304", "978-0-00-000000-2", "9781234567897"}
	books, _, err := client.BooksAPI.GetBooksByIsbns(ctx).
		BookBatchRequest(*isbnlab.NewBookBatchRequest(isbns)).
		Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/batch/book", "")
	if rec.method != http.MethodPost {
		t.Errorf("method = %q, want POST", rec.method)
	}
	if rec.contentType != "application/json" {
		t.Errorf("Content-Type = %q", rec.contentType)
	}
	var sent map[string]any
	if err := json.Unmarshal(rec.body, &sent); err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"isbns": []any{isbns[0], isbns[1], isbns[2]}}; !reflect.DeepEqual(sent, want) {
		t.Errorf("body = %s", rec.body)
	}

	// Misses are left out, so match by ISBN, not by position.
	if len(books) != 2 || books[0].GetIsbn13() != "9780765302304" || books[1].GetIsbn13() != "9780000000002" {
		t.Fatalf("books = %+v", books)
	}
	if books[0].OtherEditions != nil {
		t.Errorf("otherEditions = %+v, want nil without include", books[0].OtherEditions)
	}
	if got := books[0].GetOtherEditionsCount(); got != 2 {
		t.Errorf("otherEditionsCount = %d", got)
	}
}

func TestGetBooksByIsbnsSendsIncludeAndLeavesTheBatchSizeToTheServer(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "", "[]")

	// Internal tokens may send more than the public 500.
	isbns := make([]string, 1000)
	for i := range isbns {
		isbns[i] = "9780765302304"
	}
	request := isbnlab.NewBookBatchRequest(isbns)
	request.SetInclude([]string{"otherEditions"})
	books, _, err := client.BooksAPI.GetBooksByIsbns(ctx).BookBatchRequest(*request).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 0 {
		t.Errorf("books = %+v, want none", books)
	}
	var sent struct {
		Isbns   []string `json:"isbns"`
		Include []string `json:"include"`
	}
	if err := json.Unmarshal(rec.body, &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent.Isbns) != 1000 || !slices.Equal(sent.Include, []string{"otherEditions"}) {
		t.Errorf("body: %d isbns, include %v", len(sent.Isbns), sent.Include)
	}
}

func TestABookWithMostFieldsEmptyStillDecodes(t *testing.T) {
	client, ctx, _ := newClient(t, 200, "book-sparse.json", "")

	book, _, err := client.BooksAPI.GetBookByIsbn(ctx, "9780000000002").Execute()
	if err != nil {
		t.Fatal(err)
	}
	if book.GetTitle() != "A Sparse Book" {
		t.Errorf("title = %q", book.GetTitle())
	}
	// A null field: GetXOk returns a nil pointer, GetX the zero value.
	if ratings, _ := book.GetRatingsOk(); ratings != nil {
		t.Error("ratings should be null")
	}
	if date, _ := book.GetPublishDateOk(); date != nil || !book.GetPublishDate().IsZero() {
		t.Error("publishDate should be null")
	}
	if book.GetContributors() != nil {
		t.Error("contributors should be null")
	}
	if len(book.GetAuthors()) != 0 {
		t.Error("authors should be empty")
	}
	series, ok := book.GetSeriesOk()
	if !ok || series == nil || series.GetName() != "Legacy Series Name" {
		t.Errorf("series = %+v", series)
	}
	if number, _ := series.GetNumberOk(); number != nil {
		t.Error("series number should be null")
	}
}

func TestSearchBooksSendsPagingParameters(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "book-search.json", "")

	books, _, err := client.BooksAPI.SearchBooks(ctx, "gathering storm").Limit(5).Page(2).Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/search/book/gathering%20storm", "limit=5&page=2")
	if len(books) == 0 || books[0].GetTitle() == "" {
		t.Errorf("books = %+v", books)
	}
}

func TestSearchBooksLeavesALargeLimitToTheServer(t *testing.T) {
	// The API clamps limit to its public maximum; the client must not refuse a larger one.
	client, ctx, rec := newClient(t, 200, "book-search.json", "")

	if _, _, err := client.BooksAPI.SearchBooks(ctx, "gathering storm").Limit(50).Execute(); err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/search/book/gathering%20storm", "limit=50")
}

func TestBookCoverAndEditions(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "book-cover.json", "")
	cover, _, err := client.BooksAPI.GetBookCoverByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/book/cover/isbn/9780765302304", "")
	if len(cover.GetCovers()) == 0 {
		t.Error("no covers")
	}
	sizes := cover.GetSizes()
	if len(sizes) != len(cover.GetCovers()) || sizes[0].GetUrl() != cover.GetCovers()[0] {
		t.Errorf("sizes = %+v", sizes)
	}
	if got := sizes[0].GetW200(); got != "https://covers.isbnlab.com/w200/9780765302304.jpg" {
		t.Errorf("w200 = %q", got)
	}
	if got := sizes[1].GetW800(); got != "https://covers.isbnlab.com/w800/9780765302304-01.jpg" {
		t.Errorf("w800 = %q", got)
	}

	client, ctx, _ = newClient(t, 200, "book-cover-elsewhere.json", "")
	elsewhere, _, err := client.BooksAPI.GetBookCoverByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	other := elsewhere.GetSizes()[1]
	if other.GetUrl() != "https://example.com/elsewhere.jpg" {
		t.Errorf("url = %q", other.GetUrl())
	}
	if w, ok := other.GetW400Ok(); w != nil || other.GetW200() != "" || other.GetW800() != "" {
		t.Errorf("widths of an image elsewhere = %v %v, want null", w, ok)
	}

	client, ctx, rec = newClient(t, 200, "book-editions.json", "")
	editions, _, err := client.BooksAPI.GetEditionsByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/editions/isbn/9780765302304", "")
	if len(editions.GetOtherEditions()) == 0 {
		t.Error("no editions")
	}
}

func TestGetAuthorDecodesPhotos(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "author.json", "")

	author, _, err := client.AuthorsAPI.GetAuthor(ctx, "1").Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/author/1", "")
	if author.GetName() != "Robert Jordan" {
		t.Errorf("name = %q", author.GetName())
	}
	if author.GetId() != 3705408 {
		t.Errorf("id = %d", author.GetId())
	}
	if birth, ok := author.GetBirthDateOk(); !ok || birth.Year() != 1948 {
		t.Errorf("birthDate = %v", birth)
	}
	photos := author.GetPhotos()
	if len(photos) == 0 || photos[0].GetUrl() == "" {
		t.Errorf("photos = %+v", photos)
	}
}

func TestPublisherSubjectAndGenre(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "publishers-by-prefix.json", "")
	publishers, _, err := client.PublishersAPI.GetPublishersByPrefix(ctx, "978-0-7653").Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/publisher/prefix/978-0-7653", "")
	if len(publishers) == 0 || publishers[0].GetName() == "" || publishers[0].GetId() != 5569 || publishers[0].GetPrefix() != "978-0-7653" {
		t.Errorf("publishers = %+v", publishers)
	}

	client, ctx, _ = newClient(t, 200, "subject.json", "")
	if subject, _, err := client.SubjectsAPI.GetSubject(ctx, "1").Execute(); err != nil || subject.GetName() == "" || subject.GetId() != 2604 {
		t.Errorf("subject = %+v, %v", subject, err)
	}

	client, ctx, rec = newClient(t, 200, "genre.json", "")
	if genre, _, err := client.GenresAPI.FindGenre(ctx, "FIC009000").Execute(); err != nil || genre.GetName() == "" || genre.GetId() != 1495 {
		t.Errorf("genre = %+v, %v", genre, err)
	}
	expectRequest(t, rec, "/api/genre/search/FIC009000", "")
}

func TestParseIsbn(t *testing.T) {
	client, ctx, rec := newClient(t, 200, "isbn-details.json", "")

	details, _, err := client.IsbnAPI.ParseIsbn(ctx, "0765302306").Execute()
	if err != nil {
		t.Fatal(err)
	}
	expectRequest(t, rec, "/api/isbn/isbn-lookup/0765302306", "")
	if details.GetIsbn13() != "9780765302304" || details.GetRegistrationGroupName() != "English language" {
		t.Errorf("details = %+v", details)
	}
}

func TestErrorsCarryStatusAndDetail(t *testing.T) {
	for _, tc := range []struct {
		status int
		detail string
	}{
		{404, "No book found for ISBN 9780000000000."},
		{403, "This endpoint needs a Standard or Pro plan."},
		{429, "Daily limit reached."},
	} {
		client, ctx, _ := newClient(t, tc.status, "", `{"title":"Error","detail":"`+tc.detail+`","status":0}`)

		_, response, err := client.BooksAPI.GetBookByIsbn(ctx, "9780000000000").Execute()

		var apiErr *isbnlab.GenericOpenAPIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("%d: err = %v, want *GenericOpenAPIError", tc.status, err)
		}
		if response == nil || response.StatusCode != tc.status {
			t.Errorf("%d: response = %v", tc.status, response)
		}
		if got := isbnlab.ErrorDetail(err); got != tc.detail {
			t.Errorf("%d: detail = %q, want %q", tc.status, got, tc.detail)
		}
	}
}

func TestTheEditionCountComesWithEveryBook(t *testing.T) {
	client, ctx, _ := newClient(t, 200, "book.json", "")
	book, _, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	if got := book.GetOtherEditionsCount(); got != int64(len(book.GetOtherEditions())) {
		t.Errorf("otherEditionsCount = %d, want %d", got, len(book.GetOtherEditions()))
	}
}

func TestAPlanWithoutEditionLinksGetsTheCountAndTheRestrictionHeaders(t *testing.T) {
	// Lowercase, as they arrive over HTTP/2.
	client, ctx, _ := newClientWithHeaders(t, 200, "book-free.json", "", map[string]string{
		"x-plan-restricted-fields": "otherEditions, previousEdition, nextEdition",
		"x-plan-upgrade":           "https://www.isbnlab.com/pricing",
	})
	book, resp, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	if book.GetOtherEditions() != nil || book.PreviousEdition.Get() != nil || book.NextEdition.Get() != nil {
		t.Errorf("edition links = %v %v %v, want null", book.OtherEditions, book.PreviousEdition, book.NextEdition)
	}
	if got := book.GetOtherEditionsCount(); got != 2 {
		t.Errorf("otherEditionsCount = %d", got)
	}
	want := []string{"otherEditions", "previousEdition", "nextEdition"}
	if got := isbnlab.RestrictedFields(resp); !slices.Equal(got, want) {
		t.Errorf("RestrictedFields = %q, want %q", got, want)
	}
	if !isbnlab.IsRestricted(resp, "nextEdition") || isbnlab.IsRestricted(resp, "title") {
		t.Error("IsRestricted")
	}
	if got := isbnlab.UpgradeURL(resp); got != "https://www.isbnlab.com/pricing" {
		t.Errorf("UpgradeURL = %q", got)
	}
}

func TestAFullResponseHasNoRestrictedFields(t *testing.T) {
	client, ctx, _ := newClient(t, 200, "book.json", "")
	_, resp, err := client.BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute()
	if err != nil {
		t.Fatal(err)
	}
	if got := isbnlab.RestrictedFields(resp); got != nil {
		t.Errorf("RestrictedFields = %q, want none", got)
	}
	if got := isbnlab.UpgradeURL(resp); got != "" {
		t.Errorf("UpgradeURL = %q, want none", got)
	}
	if isbnlab.RestrictedFields(nil) != nil || isbnlab.UpgradeURL(nil) != "" {
		t.Error("a nil response should have no restrictions")
	}
}

func TestARedirectToAnotherOriginDoesNotCarryTheToken(t *testing.T) {
	var auth, custom string
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached, auth, custom = true, r.Header.Get("Authorization"), r.Header.Get("X-Custom")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	defer other.Close()
	// The same host on another port: net/http alone would send the token along.
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.Path, http.StatusFound)
	}))
	defer first.Close()

	cfg := isbnlab.NewConfiguration()
	cfg.Servers = isbnlab.ServerConfigurations{{URL: first.URL}}
	cfg.AddDefaultHeader("X-Custom", "secret")
	ctx := context.WithValue(context.Background(), isbnlab.ContextAccessToken, "test-token")
	if _, _, err := isbnlab.NewAPIClient(cfg).BooksAPI.GetBookByIsbn(ctx, "9780765302304").Execute(); err != nil {
		t.Fatal(err)
	}
	if !reached || auth != "" || custom != "" {
		t.Errorf("reached = %v, Authorization = %q, X-Custom = %q, want a request without either", reached, auth, custom)
	}
}
