package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	books []Book
	index map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	if id < 0 || title == "" {
		return false
	}
	if c.index == nil {
		c.index = make(map[int]int)
	}
	if _, exists := c.index[id]; exists {
		return false
	}
	c.books = append(c.books, Book{ID: id, Title: title})
	c.index[id] = len(c.books) - 1
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	position, exists := c.index[id]
	if !exists {
		return Book{}, false
	}
	return c.books[position], true
}

func (c *Catalog) Books() []Book {
	result := make([]Book, len(c.books))
	copy(result, c.books)
	return result
}

func ValidPeriod(days int) bool {
	return days >= 1 && days <= 30
}

func (c *Catalog) Borrow(id, days int) string {
	position, exists := c.index[id]
	if !exists {
		return "MISSING"
	}
	if !ValidPeriod(days) {
		return "INVALID_DAYS"
	}
	if c.books[position].LoanDays != 0 {
		return "ON_LOAN"
	}
	c.books[position].LoanDays = days
	return "OK"
}

func (c *Catalog) Return(id int) string {
	position, exists := c.index[id]
	if !exists {
		return "MISSING"
	}
	if c.books[position].LoanDays == 0 {
		return "AVAILABLE"
	}
	c.books[position].LoanDays = 0
	return "OK"
}
