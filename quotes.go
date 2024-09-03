package main

// Quote represents a single quote with author and category
type Quote struct {
	Text     string
	Author   string
	Category string
}

// GetAllQuotes returns a collection of quotes
func GetAllQuotes() []Quote {
	return []Quote{
		{
			Text:     "The only way to do great work is to love what you do.",
			Author:   "Steve Jobs",
			Category: "Motivation",
		},
		{
			Text:     "Innovation distinguishes between a leader and a follower.",
			Author:   "Steve Jobs",
			Category: "Innovation",
		},
		{
			Text:     "Be yourself; everyone else is already taken.",
			Author:   "Oscar Wilde",
			Category: "Wisdom",
		},
		{
			Text:     "The future belongs to those who believe in the beauty of their dreams.",
			Author:   "Eleanor Roosevelt",
			Category: "Inspiration",
		},
		{
			Text:     "It is during our darkest moments that we must focus to see the light.",
			Author:   "Aristotle",
			Category: "Wisdom",
		},
		{
			Text:     "Success is not final, failure is not fatal: it is the courage to continue that counts.",
			Author:   "Winston Churchill",
			Category: "Success",
		},
		{
			Text:     "The way to get started is to quit talking and begin doing.",
			Author:   "Walt Disney",
			Category: "Action",
		},
		{
			Text:     "Life is what happens to you while you're busy making other plans.",
			Author:   "John Lennon",
			Category: "Life",
		},
		{
			Text:     "The greatest glory in living lies not in never falling, but in rising every time we fall.",
			Author:   "Nelson Mandela",
			Category: "Perseverance",
		},
		{
			Text:     "The only impossible journey is the one you never begin.",
			Author:   "Tony Robbins",
			Category: "Motivation",
		},
	}
}

// GetCategories returns all unique categories from quotes
func GetCategories(quotes []Quote) []string {
	categoryMap := make(map[string]bool)
	var categories []string

	for _, quote := range quotes {
		if !categoryMap[quote.Category] {
			categoryMap[quote.Category] = true
			categories = append(categories, quote.Category)
		}
	}
	return categories
}

// GetRandomQuote returns a random quote from the provided slice
func GetRandomQuote(quotes []Quote) Quote {
	if len(quotes) == 0 {
		return Quote{}
	}
	return quotes[rand.Intn(len(quotes))]
}

// GetQuotesByCategory returns all quotes from a specific category
func GetQuotesByCategory(quotes []Quote, category string) []Quote {
	var result []Quote
	for _, quote := range quotes {
		if quote.Category == category {
			result = append(result, quote)
		}
	}
	return result
}

// GetQuotesByAuthor returns all quotes from a specific author
func GetQuotesByAuthor(quotes []Quote, author string) []Quote {
	var result []Quote
	for _, quote := range quotes {
		if quote.Author == author {
			result = append(result, quote)
		}
	}
	return result
}

// DisplayQuote prints a quote in a formatted way
func DisplayQuote(quote Quote) {
	fmt.Printf("💬 \"%s\"\n", quote.Text)
	fmt.Printf("   — %s\n\n", quote.Author)
}