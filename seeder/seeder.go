package seeder

import (
	"log"
	"library-backend/config"
	"library-backend/internal/models"
)

// Seed initial data
func Seed() {
	db := config.DB

	if db == nil {
		log.Fatal("DB is not initialized. Call config.ConnectDB() first")
	}

	log.Println("Seeding initial data...")

	// ================= Authors =================
	authors := []models.Author{
		{Name: "J.K. Rowling"},
		{Name: "George R.R. Martin"},
		{Name: "Agatha Christie"},
	}

	for _, author := range authors {
		db.FirstOrCreate(&author, models.Author{Name: author.Name})
	}

	// ================= Categories =================
	categories := []models.Category{
		{Name: "Fantasy"},
		{Name: "Mystery"},
		{Name: "Science Fiction"},
	}

	for _, category := range categories {
		db.FirstOrCreate(&category, models.Category{Name: category.Name})
	}

	// ================= Books =================
	books := []models.Book{
		{Title: "Harry Potter and the Philosopher's Stone", AuthorID: 1, CategoryID: 1, Stock: 10},
		{Title: "A Game of Thrones", AuthorID: 2, CategoryID: 1, Stock: 5},
		{Title: "Murder on the Orient Express", AuthorID: 3, CategoryID: 2, Stock: 7},
	}

	for _, book := range books {
		db.FirstOrCreate(&book, models.Book{Title: book.Title})
	}

	// ================= Members =================
	members := []models.Member{
		{Name: "Alice", Email: "alice@example.com", Phone: "081234567890"},
		{Name: "Bob", Email: "bob@example.com", Phone: "082345678901"},
	}

	for _, member := range members {
		db.FirstOrCreate(&member, models.Member{Email: member.Email})
	}

	log.Println("Seeding completed!")
}
