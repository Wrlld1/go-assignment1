package library

import (
	"bufio"
	"errors"
	"fmt"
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
	_, exists := l.books[b.ID]
	if exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return errors.New("book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return errors.New("book was not borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var result []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			result = append(result, book)
		}
	}
	return result
}

func readLine(scanner *bufio.Scanner, text string) string {
	fmt.Print(text)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func Run(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		choice := readLine(scanner, "> ")

		if choice == "1" {
			id := readLine(scanner, "ID: ")
			title := readLine(scanner, "Title: ")
			author := readLine(scanner, "Author: ")
			book := Book{ID: id, Title: title, Author: author}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		} else if choice == "2" {
			id := readLine(scanner, "ID: ")
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		} else if choice == "3" {
			id := readLine(scanner, "ID: ")
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		} else if choice == "4" {
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		} else if choice == "0" {
			return
		} else {
			fmt.Println("Wrong choice")
		}
	}
}