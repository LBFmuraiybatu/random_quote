package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Display welcome message
	fmt.Println("🎯 Random Quote Generator")
	fmt.Println("========================")

	// Get all quotes
	quotes := GetAllQuotes()

	// Display available categories
	categories := GetCategories(quotes)
	fmt.Printf("\nAvailable categories: ")
	for i, category := range categories {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(category)
	}
	fmt.Println()

	// Generate and display random quotes
	fmt.Println("\n📖 Random Quotes:")
	fmt.Println("----------------")

	// Display 3 random quotes
	for i := 0; i < 3; i++ {
		quote := GetRandomQuote(quotes)
		DisplayQuote(quote)
	}

	// Display quotes by category
	fmt.Println("\n📚 Quotes by Category:")
	fmt.Println("---------------------")
	
	for _, category := range categories {
		categoryQuotes := GetQuotesByCategory(quotes, category)
		if len(categoryQuotes) > 0 {
			quote := GetRandomQuote(categoryQuotes)
			fmt.Printf("\n%s:\n", category)
			DisplayQuote(quote)
		}
	}
}