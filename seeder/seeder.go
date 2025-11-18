package seeder

import (
	"log"
	"time"

	"library-backend/config"
	"library-backend/internal/models"
)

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

	// Save and retrieve updated authors (with ID)
	for i := range authors {
		db.FirstOrCreate(&authors[i], models.Author{Name: authors[i].Name})
	}

	// ================= Categories =================
	categories := []models.Category{
		{Name: "Fantasy"},
		{Name: "Mystery"},
		{Name: "Science Fiction"},
	}

	for i := range categories {
		db.FirstOrCreate(&categories[i], models.Category{Name: categories[i].Name})
	}

	// ================= Books =================
	books := []models.Book{
		{
			Title:      "Harry Potter and the Philosopher's Stone",
			AuthorID:   authors[0].ID,
			CategoryID: categories[0].ID,
			Stock:      10,
		},
		{
			Title:      "A Game of Thrones",
			AuthorID:   authors[1].ID,
			CategoryID: categories[0].ID,
			Stock:      5,
		},
		{
			Title:      "Murder on the Orient Express",
			AuthorID:   authors[2].ID,
			CategoryID: categories[1].ID,
			Stock:      7,
		},
	}

	for i := range books {
		db.FirstOrCreate(&books[i], models.Book{Title: books[i].Title})
	}

	// ================= Members =================
	members := []models.Member{
		{Name: "Alice", Email: "alice@example.com", Phone: "081234567890"},
		{Name: "Bob", Email: "bob@example.com", Phone: "082345678901"},
	}

	for i := range members {
		db.FirstOrCreate(&members[i], models.Member{Email: members[i].Email})
	}

	// ================= Loans (opsional) =================
	// Hanya buat loan awal jika stock cukup
	for i := 0; i < 2; i++ {
		loan := models.Loan{
			BookID:   books[i].ID,
			MemberID: members[i].ID,
			Status:   "borrowed",
			LoanDate: time.Now(),
		}
		db.FirstOrCreate(&loan, models.Loan{BookID: loan.BookID, MemberID: loan.MemberID})
		// Kurangi stock buku
		var book models.Book
		if err := db.First(&book, books[i].ID).Error; err == nil {
			book.Stock -= 1
			db.Save(&book)
		}
	}

	log.Println("Seeding completed!")
}
