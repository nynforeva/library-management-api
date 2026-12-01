package services

import (
	"sort"
	"strings"

	"library-management-api/internal/models"
	"library-management-api/internal/storage"
)

type Service struct {
	Store *storage.Memory
}

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	return e.Message
}

func NewService(store *storage.Memory) *Service {
	return &Service{Store: store}
}

func ValidateBook(book *models.Book) error {
	book.Title = strings.TrimSpace(book.Title)
	book.Author = strings.TrimSpace(book.Author)
	book.Genre = strings.TrimSpace(book.Genre)

	if book.Title == "" || book.Author == "" || book.Genre == "" {
		return &APIError{400, "INVALID_BOOK", "Заполните обязательные поля"}
	}

	if book.Year <= 0 || book.TotalCopies <= 0 {
		return &APIError{400, "INVALID_BOOK", "Некорректный год или количество экземпляров"}
	}

	return nil
}

func (s *Service) GetBooks() []models.Book {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	books := make([]models.Book, 0)

	for _, book := range s.Store.Books {
		books = append(books, book)
	}

	sort.Slice(books, func(i, j int) bool {
		return books[i].ID < books[j].ID
	})

	return books
}

func (s *Service) GetBook(id int) (*models.Book, error) {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	book, exists := s.Store.Books[id]

	if !exists {
		return nil, &APIError{404, "BOOK_NOT_FOUND", "Книга не найдена"}
	}

	return &book, nil
}

func (s *Service) CreateBook(book models.Book) (*models.Book, error) {
	if err := ValidateBook(&book); err != nil {
		return nil, err
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	book.ID = s.Store.NextBookID
	book.AvailableCopies = book.TotalCopies

	s.Store.Books[book.ID] = book
	s.Store.NextBookID++

	return &book, nil
}

func (s *Service) UpdateBook(id int, book models.Book) (*models.Book, error) {
	if err := ValidateBook(&book); err != nil {
		return nil, err
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	oldBook, exists := s.Store.Books[id]

	if !exists {
		return nil, &APIError{404, "BOOK_NOT_FOUND", "Книга не найдена"}
	}

	borrowed := oldBook.TotalCopies - oldBook.AvailableCopies

	if book.TotalCopies < borrowed {
		return nil, &APIError{409, "INVALID_COPIES", "Количество экземпляров меньше количества выданных книг"}
	}

	book.ID = id
	book.AvailableCopies = book.TotalCopies - borrowed

	s.Store.Books[id] = book

	return &book, nil
}

func (s *Service) DeleteBook(id int) error {
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	if _, exists := s.Store.Books[id]; !exists {
		return &APIError{404, "BOOK_NOT_FOUND", "Книга не найдена"}
	}

	for _, loan := range s.Store.Loans {
		if loan.BookID == id && !loan.IsReturned {
			return &APIError{409, "BOOK_HAS_ACTIVE_LOANS", "У книги имеются активные выдачи"}
		}
	}

	delete(s.Store.Books, id)

	return nil
}

func (s *Service) SearchBooks(title, author, genre string, year int) []models.Book {
	books := s.GetBooks()
	result := make([]models.Book, 0)

	for _, book := range books {
		if title != "" && !strings.Contains(strings.ToLower(book.Title), strings.ToLower(title)) {
			continue
		}

		if author != "" && !strings.Contains(strings.ToLower(book.Author), strings.ToLower(author)) {
			continue
		}

		if genre != "" && !strings.EqualFold(book.Genre, genre) {
			continue
		}

		if year != 0 && book.Year != year {
			continue
		}

		result = append(result, book)
	}

	return result
}
