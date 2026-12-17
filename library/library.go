package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, ok := l.books[id]
	if !ok {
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
	b, ok := l.books[id]
	if !ok {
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
	var available []Book
	for _, b := range l.books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	return available
}

func prompt(reader *bufio.Reader, label string) string {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "0"
	}
	return strings.TrimSpace(line)
}

func RunLibrary() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		switch prompt(reader, "> ") {
		case "1":
			id := prompt(reader, "ID: ")
			title := prompt(reader, "Title: ")
			author := prompt(reader, "Author: ")
			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			if err := lib.BorrowBook(prompt(reader, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			if err := lib.ReturnBook(prompt(reader, "ID: ")); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			for _, b := range lib.ListAvailableBooks() {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}