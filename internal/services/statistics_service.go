package services

import (
	"sort"
	"time"
)

type PopularBook struct {
	BookID    int    `json:"bookId"`
	Title     string `json:"title"`
	LoanCount int    `json:"loanCount"`
}

type Statistics struct {
	TotalBooks             int           `json:"totalBooks"`
	TotalCopies            int           `json:"totalCopies"`
	AvailableCopies        int           `json:"availableCopies"`
	TotalReaders           int           `json:"totalReaders"`
	ActiveLoans            int           `json:"activeLoans"`
	OverdueLoans           int           `json:"overdueLoans"`
	AvailabilityPercentage float64       `json:"availabilityPercentage"`
	TopBooks               []PopularBook `json:"topBooks"`
	MonthlyLoans           [12]int       `json:"monthlyLoans"`
}

func CalculateAvailability(available, total int) float64 {
	if total == 0 {
		return 0
	} else {
		return float64(available) / float64(total) * 100
	}
}

func (s *Service) GetStatistics() Statistics {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	stats := Statistics{
		TotalBooks:   len(s.Store.Books),
		TotalReaders: len(s.Store.Readers),
		TopBooks:     make([]PopularBook, 0),
	}

	bookCounts := make(map[int]int)
	now := time.Now()

	for _, book := range s.Store.Books {
		stats.TotalCopies += book.TotalCopies
		stats.AvailableCopies += book.AvailableCopies
	}

	for _, loan := range s.Store.Loans {
		bookCounts[loan.BookID]++

		month := int(loan.BorrowedAt.Month()) - 1
		stats.MonthlyLoans[month]++

		if !loan.IsReturned {
			stats.ActiveLoans++

			if now.After(loan.DueDate) {
				stats.OverdueLoans++
			}
		}
	}

	for id, count := range bookCounts {
		if book, exists := s.Store.Books[id]; exists {
			stats.TopBooks = append(stats.TopBooks, PopularBook{
				BookID:    id,
				Title:     book.Title,
				LoanCount: count,
			})
		}
	}

	sort.Slice(stats.TopBooks, func(i, j int) bool {
		if stats.TopBooks[i].LoanCount == stats.TopBooks[j].LoanCount {
			return stats.TopBooks[i].BookID < stats.TopBooks[j].BookID
		}

		return stats.TopBooks[i].LoanCount > stats.TopBooks[j].LoanCount
	})

	if len(stats.TopBooks) > 3 {
		stats.TopBooks = stats.TopBooks[:3]
	}

	stats.AvailabilityPercentage = CalculateAvailability(
		stats.AvailableCopies,
		stats.TotalCopies,
	)

	return stats
}
