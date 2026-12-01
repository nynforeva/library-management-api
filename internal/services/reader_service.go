package services

import (
	"net/mail"
	"sort"
	"strings"

	"library-management-api/internal/models"
)

func ValidateReader(reader *models.Reader) error {
	reader.FirstName = strings.TrimSpace(reader.FirstName)
	reader.LastName = strings.TrimSpace(reader.LastName)
	reader.Email = strings.ToLower(strings.TrimSpace(reader.Email))

	if reader.FirstName == "" || reader.LastName == "" {
		return &APIError{400, "INVALID_READER", "Имя и фамилия обязательны"}
	}

	address, err := mail.ParseAddress(reader.Email)

	if err != nil || address.Address != reader.Email {
		return &APIError{400, "INVALID_EMAIL", "Некорректный Email"}
	}

	if reader.Age <= 0 || reader.Age > 120 {
		return &APIError{400, "INVALID_AGE", "Некорректный возраст"}
	}

	return nil
}

func (s *Service) GetReaders() []models.Reader {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	readers := make([]models.Reader, 0)

	for _, reader := range s.Store.Readers {
		readers = append(readers, reader)
	}

	sort.Slice(readers, func(i, j int) bool {
		return readers[i].ID < readers[j].ID
	})

	return readers
}

func (s *Service) GetReader(id int) (*models.Reader, error) {
	s.Store.Mu.RLock()
	defer s.Store.Mu.RUnlock()

	reader, exists := s.Store.Readers[id]

	if !exists {
		return nil, &APIError{404, "READER_NOT_FOUND", "Читатель не найден"}
	}

	return &reader, nil
}

func (s *Service) emailExists(email string, excludedID int) bool {
	for id, reader := range s.Store.Readers {
		if id != excludedID && strings.EqualFold(reader.Email, email) {
			return true
		}
	}

	return false
}

func (s *Service) CreateReader(reader models.Reader) (*models.Reader, error) {
	if err := ValidateReader(&reader); err != nil {
		return nil, err
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	if s.emailExists(reader.Email, 0) {
		return nil, &APIError{409, "EMAIL_ALREADY_EXISTS", "Email уже зарегистрирован"}
	}

	reader.ID = s.Store.NextReaderID
	s.Store.Readers[reader.ID] = reader
	s.Store.NextReaderID++

	return &reader, nil
}

func (s *Service) UpdateReader(id int, reader models.Reader) (*models.Reader, error) {
	if err := ValidateReader(&reader); err != nil {
		return nil, err
	}

	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	if _, exists := s.Store.Readers[id]; !exists {
		return nil, &APIError{404, "READER_NOT_FOUND", "Читатель не найден"}
	}

	if s.emailExists(reader.Email, id) {
		return nil, &APIError{409, "EMAIL_ALREADY_EXISTS", "Email уже зарегистрирован"}
	}

	reader.ID = id
	s.Store.Readers[id] = reader

	return &reader, nil
}

func (s *Service) DeleteReader(id int) error {
	s.Store.Mu.Lock()
	defer s.Store.Mu.Unlock()

	if _, exists := s.Store.Readers[id]; !exists {
		return &APIError{404, "READER_NOT_FOUND", "Читатель не найден"}
	}

	for _, loan := range s.Store.Loans {
		if loan.ReaderID == id && !loan.IsReturned {
			return &APIError{409, "READER_HAS_ACTIVE_LOANS", "У читателя имеются активные выдачи"}
		}
	}

	delete(s.Store.Readers, id)

	return nil
}

func (s *Service) SearchReaders(name string) []models.Reader {
	readers := s.GetReaders()
	result := make([]models.Reader, 0)

	name = strings.ToLower(strings.TrimSpace(name))

	for _, reader := range readers {
		fullName := strings.ToLower(reader.FirstName + " " + reader.LastName)

		if strings.Contains(fullName, name) {
			result = append(result, reader)
		}
	}

	return result
}
