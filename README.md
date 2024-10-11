# Random Quote Generator

A simple Go application that generates random quotes from different categories and authors.

## Features

- Generates random quotes from various categories
- Supports multiple categories: wisdom, motivation, humor, technology
- Displays author information
- Can filter quotes by specific category

## Installation

1. Make sure you have Go installed (version 1.16 or higher)
2. Clone or download the project files
3. Navigate to the project directory

## Usage

### Basic Usage

Run the application:

```bash
go run main.go quotes.go
```

This will display:
- 5 random quotes from all categories
- 1 specific quote from the 'motivation' category

### Customization

You can modify the quotes by editing the `quotes` slice in the `NewQuoteService()` function in `quotes.go`. Add new quotes following this format:

```go
{
    Text:     "Your quote here",
    Author:   "Author Name",
    Category: "category-name",
},
```

### Available Methods

The `QuoteService` provides these methods:

- `GetRandomQuote()` - Returns a random quote from all categories
- `GetQuoteByCategory(category)` - Returns a random quote from a specific category
- `GetAllCategories()` - Returns a list of all available categories

## Example Output

```
=== Random Quote Generator ===
Available categories: wisdom, motivation, humor, technology

Quote 1:
  "The only true wisdom is in knowing you know nothing."
  - Socrates (wisdom)

Quote 2:
  "I'm not lazy, I'm on energy saving mode."
  - Anonymous (humor)

=== Quote from 'motivation' category ===
  "The way to get started is to quit talking and begin doing."
  - Walt Disney
```

## Extending the Application

You can extend this application by:
- Adding more quotes and categories
- Implementing a REST API
- Adding persistence with a database
- Creating a web interface
- Adding quote search functionality

## License

This is a simple educational project. Feel free to use and modify as needed.