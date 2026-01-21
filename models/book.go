package models

import "errors"

type Book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}

var Books = []Book{
	{
		ID:       "1",
		Title:    "The Go Programming Language",
		Author:   "Alan Donovan",
		Quantity: 1,
	},
	{
		ID:       "2",
		Title:    "Clean Code",
		Author:   "Robert C. Martin",
		Quantity: 1,
	},
	{
		ID:       "3",
		Title:    "Design Patterns",
		Author:   "Gang of Four",
		Quantity: 1,
	},
	{
		ID:       "4",
		Title:    "Concurrency in Go",
		Author:   "Katherine Cox-Buday",
		Quantity: 1,
	},
	{
		ID:       "5",
		Title:    "The Pragmatic Programmer",
		Author:   "David Thomas",
		Quantity: 1,
	},
}

func GetBookByID(id string) (*Book, error) {
	for i := range Books {
		if Books[i].ID == id {
			return &Books[i], nil
		}
	}
	return nil, errors.New("book not found")
}
