# Week 2 — Modeling a Catalog in Go

## Why the catalog uses both a slice and a map

The catalog uses a **slice** (`books []Book`) to keep books in the exact order they were added, which makes listing all books simple and predictable. It also uses a **map** (`byID map[int]int`) to find a book by its ID or check for duplicate IDs in one step instead of scanning every element. The map stores only the index of each book in the slice rather than a copy of the book, so each book exists in only one place and can never get out of sync.

## Notes on Advanced Exercises

- **A1 (Rename):** `Rename` only needs to update `c.books[i].Title` because `byID` stores only the position in the slice, not a separate copy of the `Book`.
- **A4 (Catalog vs SliceCatalog for 100,000 books):** `Catalog` is much faster because `FindByID` uses a map lookup in O(1) time (one step). `SliceCatalog` checks books one by one in a loop (O(n)), which can take up to 100,000 comparisons.
