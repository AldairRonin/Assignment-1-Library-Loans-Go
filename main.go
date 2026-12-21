package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

func describe(f catalog.Finder, id int) string {
	book, found := f.Lookup(id)
	if !found {
		return fmt.Sprintf("%d MISSING", id)
	}
	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", book.ID, book.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", book.ID, book.Title, book.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	available := 0
	onLoan := 0
	for _, book := range c.Books() {
		if book.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}
	fmt.Printf("TOTAL %d AVAILABLE %d ON_LOAN %d\n", available+onLoan, available, onLoan)
}

func main() {
	var c catalog.Catalog

	// Deferred calls run in last-in, first-out order.
	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	for _, item := range []struct {
		id    int
		title string
	}{{42, "Dune"}, {7, "Solaris"}, {42, "Other"}, {0, "Dune"}} {
		fmt.Printf("ADD %d %t\n", item.id, c.Add(item.id, item.title))
	}

	for _, request := range []struct {
		id   int
		days int
	}{{42, 14}, {42, 7}, {7, 0}, {99, 10}, {7, 30}} {
		fmt.Printf("BORROW %d %d %s\n", request.id, request.days, c.Borrow(request.id, request.days))
	}

	fmt.Printf("RETURN 42 %s\n", c.Return(42))

	for _, book := range c.Books() {
		fmt.Println(describe(&c, book.ID))
	}
	fmt.Println(describe(&c, 99))
}
