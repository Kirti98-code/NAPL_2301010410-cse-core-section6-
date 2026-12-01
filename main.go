
package main

import "fmt"

// Book structure
type Book struct {
	Title  string
	Price  float64
	Copies int
}

// Value receiver method
func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

// Pointer receiver method
func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price - (b.Price * percent / 100)
}

func main() {

	// Creating two books
	book1 := Book{"Go Programming", 500, 3}
	book2 := Book{"Python Basics", 800, 2}

	// Printing total values
	fmt.Println("Book 1 Total Value:", book1.TotalValue())
	fmt.Println("Book 2 Total Value:", book2.TotalValue())

	// Applying 10% discount to first book
	book1.ApplyDiscount(10)

	// Printing updated price and total value
	fmt.Println("\nAfter 10% Discount:")
	fmt.Println("New Price:", book1.Price)
	fmt.Println("New Total Value:", book1.TotalValue())
}