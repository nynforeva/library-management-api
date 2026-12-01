package storage

import (
	"sync"

	"library-management-api/internal/models"
)

type Memory struct {
	Mu           sync.RWMutex
	Books        map[int]models.Book
	Readers      map[int]models.Reader
	Loans        map[int]models.Loan
	NextBookID   int
	NextReaderID int
	NextLoanID   int
}

func NewMemory() *Memory {
	return &Memory{
		Books:        make(map[int]models.Book),
		Readers:      make(map[int]models.Reader),
		Loans:        make(map[int]models.Loan),
		NextBookID:   1,
		NextReaderID: 1,
		NextLoanID:   1,
	}
}
