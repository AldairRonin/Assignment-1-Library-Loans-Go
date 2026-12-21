# Assignment 1: Library loans in Go

## Student information
- Name: Adilkhan Aldiar
- Group: SE-2519
- GitHub repository: https://github.com/AldairRonin/Assignment-1-Library-Loans-Go

## Requirements
Go 1.26 or later.

## Run
From the directory containing `go.mod`:

```bash
go test ./...
go run .
```

## Design notes
The catalog uses a private slice and a private map for different purposes. The slice stores books in their arrival order, which makes listing straightforward. The map associates each book ID with its position in the slice, allowing the program to find a book without scanning the whole slice.

A map lookup returns both a position and an `exists` boolean. The boolean distinguishes a missing ID from a valid entry at position zero; ID zero is also a valid book ID. The `Books` method returns a copy so callers cannot change the catalog's internal slice by editing the returned value.

`Borrow` checks conditions in the required order: missing ID, invalid period, then an already active loan. It changes `LoanDays` only after all checks pass. `Return` reports `MISSING` for an unknown ID, `AVAILABLE` for a book that is already on the shelf, and otherwise resets `LoanDays` to zero.

The program defers the `CLOSED` message first and the summary second. Deferred calls run in last-in, first-out order, so the summary runs first when `main` returns and `CLOSED` is printed last. The summary reads the catalog at execution time, after all requests have been processed, and therefore counts the final state.

## Additional checks

### Check 1: return a book that is already available
- Starting state: book ID `0`, title `Dune`, `LoanDays = 0`.
- Request: `Return(0)`.
- Expected result: `AVAILABLE`.
- Actual result: `AVAILABLE`; the book remains available (`LoanDays = 0`).

### Check 2: invalid loan period for a book already on loan
- Starting state: book ID `5`, title `Foundation`, already borrowed for 10 days.
- Request: `Borrow(5, 0)`.
- Expected result: `INVALID_DAYS`, with the existing loan unchanged.
- Actual result: `INVALID_DAYS`; `LoanDays` remains `10`.

## AI assistance acknowledgement
OpenAI ChatGPT was used to help interpret the assignment brief, draft parts of the Go implementation, and prepare the README. The implementation was checked by running the supplied and additional Go tests and comparing the program output with `expected.txt`. The student should review the code, understand each operation, and be prepared to explain and modify it during the individual defence.
