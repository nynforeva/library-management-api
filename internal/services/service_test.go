package services

import (
	"sync"
	"testing"
	"time"

	"library-management-api/internal/models"
	"library-management-api/internal/storage"
)

func prepareTest(t *testing.T, copies int) *Service {
	t.Helper()

	s := NewService(storage.NewMemory())

	_, err := s.CreateBook(models.Book{
		Title:       "Портрет Дориана Грея",
		Author:      "Оскар Уайльд",
		Year:        1890,
		Genre:       "Роман",
		TotalCopies: copies,
	})

	if err != nil {
		t.Fatal(err)
	}

	_, err = s.CreateReader(models.Reader{
		FirstName: "Аделина",
		LastName:  "Волкова",
		Email:     "adelina@example.com",
		Age:       22,
		IsActive:  true,
	})

	if err != nil {
		t.Fatal(err)
	}

	return s
}

func checkError(t *testing.T, err error, code string) {
	t.Helper()

	apiError, ok := err.(*APIError)

	if !ok || apiError.Code != code {
		t.Fatalf("Expected %s, got %v", code, err)
	}
}

func TestDuplicateEmail(t *testing.T) {
	s := prepareTest(t, 1)

	_, err := s.CreateReader(models.Reader{
		FirstName: "София",
		LastName:  "Белова",
		Email:     "adelina@example.com",
		Age:       20,
		IsActive:  true,
	})

	checkError(t, err, "EMAIL_ALREADY_EXISTS")
}

func TestBorrowAndReturn(t *testing.T) {
	s := prepareTest(t, 1)

	loan, err := s.BorrowBook(1, 1)

	if err != nil {
		t.Fatal(err)
	}

	book, err := s.GetBook(1)

	if err != nil {
		t.Fatal(err)
	}

	if book.AvailableCopies != 0 {
		t.Fatal("Incorrect available copies")
	}

	_, err = s.BorrowBook(1, 1)
	checkError(t, err, "BOOK_NOT_AVAILABLE")

	checkError(t, s.DeleteBook(1), "BOOK_HAS_ACTIVE_LOANS")
	checkError(t, s.DeleteReader(1), "READER_HAS_ACTIVE_LOANS")

	returned, err := s.ReturnBook(loan.ID)

	if err != nil {
		t.Fatal(err)
	}

	if !returned.IsReturned || returned.ReturnedAt == nil {
		t.Fatal("Incorrect return status")
	}

	book, err = s.GetBook(1)

	if err != nil {
		t.Fatal(err)
	}

	if book.AvailableCopies != 1 {
		t.Fatal("Copies were not restored")
	}

	_, err = s.ReturnBook(loan.ID)
	checkError(t, err, "ALREADY_RETURNED")
}

func TestInactiveReader(t *testing.T) {
	s := prepareTest(t, 2)

	reader, err := s.GetReader(1)

	if err != nil {
		t.Fatal(err)
	}

	reader.IsActive = false

	_, err = s.UpdateReader(1, *reader)

	if err != nil {
		t.Fatal(err)
	}

	_, err = s.BorrowBook(1, 1)
	checkError(t, err, "READER_INACTIVE")

	_, err = s.BorrowBook(999, 1)
	checkError(t, err, "BOOK_NOT_FOUND")

	_, err = s.BorrowBook(1, 999)
	checkError(t, err, "READER_NOT_FOUND")
}

func TestLoanLimit(t *testing.T) {
	s := prepareTest(t, 10)

	for i := 0; i < 5; i++ {
		_, err := s.BorrowBook(1, 1)

		if err != nil {
			t.Fatal(err)
		}
	}

	_, err := s.BorrowBook(1, 1)
	checkError(t, err, "LOAN_LIMIT_EXCEEDED")

	if s.CountActiveLoans(1) != 5 {
		t.Fatal("Incorrect active loans count")
	}
}

func TestOverdueStatistics(t *testing.T) {
	s := prepareTest(t, 2)

	loan, err := s.BorrowBook(1, 1)

	if err != nil {
		t.Fatal(err)
	}

	s.Store.Mu.Lock()

	record := s.Store.Loans[loan.ID]
	record.DueDate = time.Now().Add(-time.Hour)
	s.Store.Loans[loan.ID] = record

	s.Store.Mu.Unlock()

	stats := s.GetStatistics()

	if stats.OverdueLoans != 1 {
		t.Fatal("Incorrect overdue loans count")
	}

	if stats.AvailabilityPercentage != 50 {
		t.Fatal("Incorrect availability percentage")
	}

	if stats.ActiveLoans != 1 {
		t.Fatal("Incorrect active loans count")
	}

	if stats.TotalBooks != 1 {
		t.Fatal("Incorrect books count")
	}

	if stats.TotalCopies != 2 || stats.AvailableCopies != 1 {
		t.Fatal("Incorrect copies count")
	}

	if stats.TotalReaders != 1 {
		t.Fatal("Incorrect readers count")
	}

	if len(stats.TopBooks) != 1 || stats.TopBooks[0].LoanCount != 1 {
		t.Fatal("Incorrect popular books")
	}

	month := int(loan.BorrowedAt.Month()) - 1

	if stats.MonthlyLoans[month] != 1 {
		t.Fatal("Incorrect monthly statistics")
	}
}

func TestConcurrentBorrow(t *testing.T) {
	s := prepareTest(t, 1)

	var wg sync.WaitGroup
	results := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, err := s.BorrowBook(1, 1)
			results <- err == nil
		}()
	}

	wg.Wait()
	close(results)

	successful := 0

	for result := range results {
		if result {
			successful++
		}
	}

	if successful != 1 {
		t.Fatalf("Expected 1 successful loan, got %d", successful)
	}

	book, err := s.GetBook(1)

	if err != nil {
		t.Fatal(err)
	}

	if book.AvailableCopies != 0 {
		t.Fatal("Incorrect available copies")
	}

	if s.CountActiveLoans(1) != 1 {
		t.Fatal("Incorrect active loans count")
	}
}
