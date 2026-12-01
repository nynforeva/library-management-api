package services

import (
	"sort"
	"time"

	"library-management-api/internal/models"
)

const MaxActiveLoans = 5
const LoanPeriodDays = 14

func (s *Service) GetLoans() []models.Loan {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	loans := make([]models.Loan, 0)

	for _, loan := range s.Store.Loans {
		loans = append(loans, loan)
	}

	sort.Slice(loans, func(i, j int) bool {
		return loans[i].ID < loans[j].ID
	})

	return loans
}

func (s *Service) GetLoan(id int) (*models.Loan, error) {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	loan, exists := s.Store.Loans[id]

	if !exists {
		return nil, &APIError{404, "LOAN_NOT_FOUND", "Выдача не найдена"}
	}

	return &loan, nil
}

func (s *Service) CountActiveLoans(readerID int) int {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	return s.countActiveLoans(readerID)
}

func (s *Service) countActiveLoans(readerID int) int {
	count := 0

	for _, loan := range s.Store.Loans {
		if loan.ReaderID == readerID && !loan.IsReturned {
			count++
		}
	}

	return count
}

func DecreaseAvailableCopies(book *models.Book) {
	book.AvailableCopies--
}

func IncreaseAvailableCopies(book *models.Book) {
	book.AvailableCopies++
}

func (s *Service) BorrowBook(bookID, readerID int) (*models.Loan, error) {
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	book, exists := s.Store.Books[bookID]

	if !exists {
		return nil, &APIError{404, "BOOK_NOT_FOUND", "Книга не найдена"}
	}

	reader, exists := s.Store.Readers[readerID]

	if !exists {
		return nil, &APIError{404, "READER_NOT_FOUND", "Читатель не найден"}
	}

	if !reader.IsActive {
		return nil, &APIError{409, "READER_INACTIVE", "Читатель неактивен"}
	}

	if book.AvailableCopies <= 0 {
		return nil, &APIError{409, "BOOK_NOT_AVAILABLE", "Нет доступных экземпляров книги"}
	}

	if s.countActiveLoans(readerID) >= MaxActiveLoans {
		return nil, &APIError{409, "LOAN_LIMIT_EXCEEDED", "Превышен лимит активных выдач"}
	}

	now := time.Now()

	loan := models.Loan{
		ID:         s.Store.NextLoanID,
		BookID:     bookID,
		ReaderID:   readerID,
		BorrowedAt: now,
		DueDate:    now.AddDate(0, 0, LoanPeriodDays),
		ReturnedAt: nil,
		IsReturned: false,
	}

	DecreaseAvailableCopies(&book)

	s.Store.Books[bookID] = book
	s.Store.Loans[loan.ID] = loan
	s.Store.NextLoanID++

	return &loan, nil
}

func (s *Service) ReturnBook(id int) (*models.Loan, error) {
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	loan, exists := s.Store.Loans[id]

	if !exists {
		return nil, &APIError{404, "LOAN_NOT_FOUND", "Выдача не найдена"}
	}

	if loan.IsReturned {
		return nil, &APIError{409, "ALREADY_RETURNED", "Книга уже возвращена"}
	}

	book, exists := s.Store.Books[loan.BookID]

	if !exists {
		return nil, &APIError{500, "INTERNAL_ERROR", "Ошибка данных выдачи"}
	}

	now := time.Now()

	loan.ReturnedAt = &now
	loan.IsReturned = true

	IncreaseAvailableCopies(&book)

	s.Store.Books[book.ID] = book
	s.Store.Loans[id] = loan

	return &loan, nil
}

func (s *Service) GetActiveLoans() []models.Loan {
	loans := s.GetLoans()
	result := make([]models.Loan, 0)

	for _, loan := range loans {
		if !loan.IsReturned {
			result = append(result, loan)
		}
	}

	return result
}

func (s *Service) GetReaderLoans(readerID int) ([]models.Loan, error) {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	if _, exists := s.Store.Readers[readerID]; !exists {
		return nil, &APIError{404, "READER_NOT_FOUND", "Читатель не найден"}
	}

	result := make([]models.Loan, 0)

	for _, loan := range s.Store.Loans {
		if loan.ReaderID == readerID {
			result = append(result, loan)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result, nil
}
