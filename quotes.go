package main

// Quote represents a single quote with author and category
type Quote struct {
	Text     string
	Author   string
	Category string
}

// QuoteService handles quote operations
type QuoteService struct {
	quotes []Quote
}

// NewQuoteService creates and initializes a new QuoteService
func NewQuoteService() *QuoteService {
	quotes := []Quote{
		{
			Text:     "The only true wisdom is in knowing you know nothing.",
			Author:   "Socrates",
			Category: "wisdom",
		},
		{
			Text:     "Life is what happens when you're busy making other plans.",
			Author:   "John Lennon",
			Category: "wisdom",
		},
		{
			Text:     "The way to get started is to quit talking and begin doing.",
			Author:   "Walt Disney",
			Category: "motivation",
		},
		{
			Text:     "Don't watch the clock; do what it does. Keep going.",
			Author:   "Sam Levenson",
			Category: "motivation",
		},
		{
			Text:     "I'm not lazy, I'm on energy saving mode.",
			Author:   "Anonymous",
			Category: "humor",
		},
		{
			Text:     "Programming isn't about what you know; it's about what you can figure out.",
			Author:   "Chris Pine",
			Category: "technology",
		},
		{
		Text:     "The best way to predict the future is to invent it.",
			Author:   "Alan Kay",
			Category: "technology",
		},
		{
			Text:     "Be yourself; everyone else is already taken.",
			Author:   "Oscar Wilde",
			Category: "wisdom",
		},
		{
			Text:     "Success is not final, failure is not fatal: it is the courage to continue that counts.",
			Author:   "Winston Churchill",
			Category: "motivation",
		},
		{
			Text:     "I would never die for my beliefs because I might be wrong.",
			Author:   "Bertrand Russell",
			Category: "humor",
		},
	}

	return &QuoteService{quotes: quotes}
}

// GetRandomQuote returns a random quote from all categories
func (qs *QuoteService) GetRandomQuote() Quote {
	randomIndex := rand.Intn(len(qs.quotes))
	return qs.quotes[randomIndex]
}

// GetQuoteByCategory returns a random quote from a specific category
func (qs *QuoteService) GetQuoteByCategory(category string) Quote {
	var categoryQuotes []Quote
	
	for _, quote := range qs.quotes {
		if quote.Category == category {
			categoryQuotes = append(categoryQuotes, quote)
		}
	}
	
	if len(categoryQuotes) == 0 {
		// Return a default quote if category not found
		return Quote{
			Text:   "Category not found",
			Author: "System",
		}
	}
	
	randomIndex := rand.Intn(len(categoryQuotes))
	return categoryQuotes[randomIndex]
}

// GetAllCategories returns all available categories
func (qs *QuoteService) GetAllCategories() []string {
	categories := make(map[string]bool)
	
	for _, quote := range qs.quotes {
		categories[quote.Category] = true
	}
	
	var result []string
	for category := range categories {
		result = append(result, category)
	}
	
	return result
}