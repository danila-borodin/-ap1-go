package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)

	// Advanced A1: Rename
	fmt.Println("\n--- Advanced ---")
	if err := c.Rename(2, "Let's Go (2nd Edition)"); err != nil {
		fmt.Println("rename error:", err)
	}
	show(c, 2)

	// Advanced A2: Search
	fmt.Println("A2 search 'go':", c.Search("go"))

	// Advanced A3: Remove (add 3rd book, remove middle one, find 3rd)
	_ = c.Add(catalog.Book{ID: 3, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})
	if err := c.Remove(2); err != nil {
		fmt.Println("remove error:", err)
	}
	fmt.Print("A3 after removing ID 2, find ID 3 -> ")
	show(c, 3)

	// Advanced A4: SliceCatalog
	sc := &catalog.SliceCatalog{}
	sc.Add(catalog.Book{ID: 10, Title: "Learning Go", Author: "Jon Bodner", Year: 2024})
	fmt.Print("A4 SliceCatalog -> ")
	show(sc, 10)

	// Basic & Intermediate exercises
	runExercises()
}
