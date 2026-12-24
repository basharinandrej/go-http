package service

import (
	"go-http/internal/model"
	"go-http/internal/repository"
)

type ItemService struct {
	repo repository.ItemRepository // интерфейс, не конкретный тип
}

func NewItemService(repo repository.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) GetAll() []model.Item {
	return s.repo.HandleGetItems()
}

func (s *ItemService) GetOne(id int) (model.Item, error) {
	return s.repo.HandleGetItemById(id)
}

func (s *ItemService) Create(item model.Item) (model.Item, error) {
	return s.repo.HandleCreateItem(item)
}
