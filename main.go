package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// Initialize random seed
	rand.Seed(time.Now().UnixNano())
	
	fmt.Println("🌟 Random Quote Generator 🌟")
	fmt.Println("=============================")
	
	// Get all quotes
	quotes := GetAllQuotes()
	
	// Display categories
	fmt.Println("\nAvailable Categories:")
	categories := GetCategories()
	for i, category := range categories {
		fmt.Printf("%d. %s\n", i+1, category)
	}
	
	// Get random quote
	randomQuote := GetRandomQuote(quotes)
	
	fmt.Printf("\n🎯 Your Random Quote:\n")
	fmt.Printf("   \"%s\"\n", randomQuote.Text)
	fmt.Printf("   — %s (%s)\n", randomQuote.Author, randomQuote.Category)
	
	// Get quote by specific category
	fmt.Printf("\n🎲 Random Quote from 'Inspirational' category:\n")
	inspirationalQuote := GetRandomQuoteByCategory(quotes, "Inspirational")
	fmt.Printf("   \"%s\"\n", inspirationalQuote.Text)
	fmt.Printf("   — %s\n", inspirationalQuote.Author)
}