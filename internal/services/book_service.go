package services

import (
	"Api-Rest-books/internal/model"
	"Api-Rest-books/internal/store"
	"errors"
)

type Services struct {
	store store.Store
}

func NewStore(store store.Store) *Services {
	return &Services{store: store}
}

func (s *Services) GetAllBooks() ([]*model.Book, error) {
	return s.store.GetAll()
}

func (s *Services) GetBookByID(id int) (*model.Book, error) {
	return s.store.GetByID(id)
}

func (s *Services) CreateBook(book *model.Book) (*model.Book, error) {
	if book.Title == "" || book.Author == "" {
		return nil, errors.New("title and author cannot be empty")
	}
	return s.store.Create(book)
}

func (s *Services) UpdateBook(id int, book *model.Book) (*model.Book, error) {
	if book.Title == "" || book.Author == "" {
		return nil, errors.New("title and author cannot be empty")
	}

	return s.store.Update(id, book)
}

func (s *Services) DeleteBook(id int) error {
	return s.store.Delete(id)
}
