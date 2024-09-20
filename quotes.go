package main

// Quote represents a single quote with text, author and category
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
			Category: "Inspirational",
		},
		{
			Text:     "Life is what happens to you while you're busy making other plans.",
			Author:   "John Lennon",
			Category: "Life",
		},
		{
			Text:     "The future belongs to those who believe in the beauty of their dreams.",
			Author:   "Eleanor Roosevelt",
			Category: "Dreams",
		},
		{
			Text:     "It is during our darkest moments that we must focus to see the light.",
			Author:   "Aristotle",
			Category: "Inspirational",
		},
		{
			Text:     "Whoever is happy will make others happy too.",
			Author:   "Anne Frank",
			Category: "Happiness",
		},
		{
			Text:     "You must be the change you wish to see in the world.",
			Author:   "Mahatma Gandhi",
			Category: "Wisdom",
		},
		{
			Text:     "The only true wisdom is in knowing you know nothing.",
			Author:   "Socrates",
			Category: "Wisdom",
		},
		{
			Text:     "That which does not kill us makes us stronger.",
			Author:   "Friedrich Nietzsche",
			Category: "Philosophy",
		},
		{
			Text:     "Be yourself; everyone else is already taken.",
			Author:   "Oscar Wilde",
			Category: "Humor",
		},
		{
			Text:     "The journey of a thousand miles begins with one step.",
			Author:   "Lao Tzu",
			Category: "Inspirational",
		},
	}
}

// GetRandomQuote returns a random quote from the collection
func GetRandomQuote(quotes []Quote) Quote {
	randomIndex := rand.Intn(len(quotes))
	return quotes[randomIndex]
}

// GetRandomQuoteByCategory returns a random quote from a specific category
func GetRandomQuoteByCategory(quotes []Quote, category string) Quote {
	var categoryQuotes []Quote
	for _, quote := range quotes {
		if quote.Category == category {
			categoryQuotes = append(categoryQuotes, quote)
		}
	}
	
	if len(categoryQuotes) == 0 {
		return Quote{Text: "No quotes found for this category", Author: "System", Category: category}
	}
	
	randomIndex := rand.Intn(len(categoryQuotes))
	return categoryQuotes[randomIndex]
}

// GetCategories returns all available categories
func GetCategories() []string {
	quotes := GetAllQuotes()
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