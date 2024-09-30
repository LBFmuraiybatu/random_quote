package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Initialize quote service
	quoteService := NewQuoteService()

	fmt.Println("=== Random Quote Generator ===")
	fmt.Println("Available categories: wisdom, motivation, humor, technology")
	fmt.Println()

	// Generate random quotes
	for i := 0; i < 5; i++ {
		quote := quoteService.GetRandomQuote()
		fmt.Printf("Quote %d:\n", i+1)
		fmt.Printf("  \"%s\"\n", quote.Text)
		fmt.Printf("  - %s (%s)\n", quote.Author, quote.Category)
		fmt.Println()
	}

	// Get quote from specific category
	fmt.Println("=== Quote from 'motivation' category ===")
	motivationQuote := quoteService.GetQuoteByCategory("motivation")
	fmt.Printf("  \"%s\"\n", motivationQuote.Text)
	fmt.Printf("  - %s\n", motivationQuote.Author)
}