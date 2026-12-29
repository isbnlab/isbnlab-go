# Changelog

Releases of the Go module `github.com/isbnlab/isbnlab-go`. Each version supports the ISBNLab API version given; the API's own changes are listed in its [documentation](https://www.isbnlab.com/api-information).

## 0.7.0 (2026-12-29, API 2.3.0)

Generated with OpenAPI Generator 7.29.0 (before: 7.14.0).

- When a request is redirected to another scheme, host or port, the API token and your `DefaultHeader` values are no longer sent there. This applies to the built-in HTTP client; one you supply keeps its own redirect policy.
- Nothing renamed or removed.

## 0.6.0 (2026-12-28, API 2.3.0)

Additions only, nothing renamed or removed.

- Each entry in a book's `Series.OtherSeries` has `PreviousBook` and `NextBook`: the `SeriesBook` before and after this one in that series, nil when there is none.

## 0.5.0 (2026-12-08, API 2.2.0)

Additions only, nothing renamed or removed.

- `Author`, `Publisher`, `Subject` and `Genre` have an integer `Id`, so a `Find...` result can be followed to the `Get...` method of its type.
- `GetPublishersByPrefix` takes a registrant prefix with or without hyphens (`978-0-7653`, `97807653`) or a whole ISBN; each publisher in the result carries the prefix that matched.

## 0.4.0 (2026-12-07, API 2.1.0)

- `SearchBooks` returns up to 10 books a page as short records (id, ISBNs, work ID, title, authors, covers, link; other fields nil); get full books with `GetBookByIsbn` or `GetBooksByIsbns`.
- The client no longer refuses a `limit` above 10 locally: the server applies the plan's cap.

## 0.3.0 (2026-11-25)

- `GetBooksByIsbns`: several books by ISBN in one request (up to 25 ISBNs on Standard, 100 on Pro, 500 on Business).

## 0.2.0 (2026-11-16)

- Books carry `otherEditionsCount`, and covers carry `sizes`.
- Helpers for the plan headers that name fields left out on a lower plan: `isbnlab.RestrictedFields()`, `IsRestricted()` and `UpgradeURL()`.

## 0.1.0 (2026-11-11)

- First release.
