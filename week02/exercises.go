package main

import (
	"fmt"

	"catalogapp/catalog"
)

// B1. Struct
type Member struct {
	ID    int
	Name  string
	Email string
}

func basicB1() {
	m1 := Member{ID: 1, Name: "Aigerim", Email: "aigerim@example.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "daniyar@example.com"

	fmt.Printf("B1: %+v\n", m1)
	fmt.Printf("B1: %+v\n", m2)
}

// B2. Predict len and cap
// Prediction: 2 3 3 3 4 6
func basicB2() {
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println("B2:", len(s), cap(s), len(t), cap(t), len(u), cap(u))
}

// B3. Missing or zero?
func basicB3() {
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]
		if !ok {
			fmt.Println("B3:", name, "-> no such student")
		} else if score == 0 {
			fmt.Println("B3:", name, "-> score 0 (present)")
		} else {
			fmt.Printf("B3: %s -> score %d\n", name, score)
		}
	}
}

// B4. Count by year
func basicB4() {
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
	}

	byYear := make(map[int]int)
	for _, b := range books {
		byYear[b.Year]++
	}
	fmt.Println("B4: books from 2022:", byYear[2022])
}

// I1. Fix the bug: pointer receiver (*Shelf) instead of value receiver (Shelf).
// With a value receiver, append modifies a copy of Shelf, so the caller sees no change.
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func interI1() {
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println("I1: shelf len:", len(sh.titles))
}

// I2. Group by author
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	grouped := make(map[string][]catalog.Book)
	for _, b := range books {
		grouped[b.Author] = append(grouped[b.Author], b)
	}
	return grouped
}

func interI2() {
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
	}

	grouped := byAuthor(books)
	fmt.Println("I2: Alex Edwards books:")
	for _, b := range grouped["Alex Edwards"] {
		fmt.Println("  -", b.Title)
	}
}

// I3. Predict sharing
// Prediction: [1 2 99 4]
func interI3() {
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println("I3:", nums)
}

// I4. Your own Finder
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func interI4() {
	fmt.Print("I4: ")
	show(emptyFinder{}, 10)
}

func runExercises() {
	fmt.Println("\n--- Practical Exercises ---")
	basicB1()
	basicB2()
	basicB3()
	basicB4()
	interI1()
	interI2()
	interI3()
	interI4()
}
