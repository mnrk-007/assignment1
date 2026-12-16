package library

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct{ books map[string]Book }

func NewLibrary() *Library { return &Library{books: make(map[string]Book)} }

func (l *Library) AddBook(b Book) error {
	b.ID = strings.TrimSpace(b.ID)
	if b.ID == "" {
		return fmt.Errorf("book ID cannot be empty")
	}
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	result := make([]Book, 0)
	for _, b := range l.books {
		if !b.IsBorrowed {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func Run(in *bufio.Scanner, out io.Writer) {
	lib := NewLibrary()
	for {
		fmt.Fprintln(out, "\n=== Library ===")
		fmt.Fprintln(out, "1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Fprint(out, "Choose: ")
		if !in.Scan() {
			return
		}
		switch strings.TrimSpace(in.Text()) {
		case "1":
			id := prompt(in, out, "ID: ")
			title := prompt(in, out, "Title: ")
			author := prompt(in, out, "Author: ")
			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Fprintln(out, "Error:", err)
			} else {
				fmt.Fprintln(out, "Book added.")
			}
		case "2":
			id := prompt(in, out, "ID: ")
			if err := lib.BorrowBook(id); err != nil {
				fmt.Fprintln(out, "Error:", err)
			} else {
				fmt.Fprintln(out, "Book borrowed.")
			}
		case "3":
			id := prompt(in, out, "ID: ")
			if err := lib.ReturnBook(id); err != nil {
				fmt.Fprintln(out, "Error:", err)
			} else {
				fmt.Fprintln(out, "Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Fprintln(out, "No available books.")
			}
			for _, b := range books {
				fmt.Fprintf(out, "%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Fprintln(out, "Invalid choice.")
		}
	}
}

func prompt(in *bufio.Scanner, out io.Writer, label string) string {
	fmt.Fprint(out, label)
	if !in.Scan() {
		return ""
	}
	return strings.TrimSpace(in.Text())
}
