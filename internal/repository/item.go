package repository

import (
	"fmt"
	"go-http/internal/model"
	"maps"
	"slices"
	"strconv"
)

var itemFirst = model.Item{
	ID:          "1",
	Title:       "Заголовок тестового item",
	Description: "Описание для тестового item",
	Price:       10000,
}
var itemSecond = model.Item{
	ID:          "2",
	Title:       "Заголовок второго тестового item",
	Description: "Описание для второго тестового item",
	Price:       15000,
}
var mapItems = map[int]model.Item{
	1: itemFirst,
	2: itemSecond,
}

type ItemRepository interface {
	HandleGetItems() []model.Item
	HandleGetItemById(id int) (model.Item, error)
	HandleCreateItem(item model.Item) (model.Item, error)
}

type InMemoryItemRepo struct {
	data   map[int]model.Item
	nextID int
}

func NewInMemoryItemRepo() *InMemoryItemRepo {
	length := len(mapItems)
	length++
	return &InMemoryItemRepo{
		data:   mapItems,
		nextID: length,
	}
}

func (r *InMemoryItemRepo) HandleGetItems() []model.Item {
	return slices.Collect(maps.Values(r.data))
}

func (r *InMemoryItemRepo) HandleGetItemById(id int) (model.Item, error) {
	item, ok := mapItems[id]
	if !ok {
		return model.Item{}, fmt.Errorf("get note %d: %w", id, model.ErrNotFound)
	}
	return item, nil
}

func (r *InMemoryItemRepo) HandleCreateItem(item model.Item) (model.Item, error) {
	length := len(mapItems)
	length++
	nextId := length

	item.ID = strconv.Itoa(length)
	mapItems[nextId] = item
	return item, nil
}
