package service

import (
	"calmhead/internal/model"
	"calmhead/internal/storage"
	"errors"
	"strings"
)

type Service struct {
	storage *storage.Storage
}

func NewService(st *storage.Storage) *Service {
	return &Service{storage: st}
}

func (s *Service) AddTask(chatID int64, text string) (model.Task, error) {
	cleanText := strings.TrimSpace(text)
	if cleanText == "" {
		return model.Task{}, errors.New("текст задачи не может быть пустым")
	}

	return s.storage.AddTask(chatID, cleanText), nil
}

func (s *Service) ListTasks(chatID int64) []model.Task {
	return s.storage.GetTasks(chatID)
}

func (s *Service) DeleteTask(chatID int64, id int) error {
	if id <= 0 {
		return errors.New("некорректный ID задачи")
	}
	return s.storage.DeleteTask(chatID, id)
}

func (s *Service) CompleteTask(chatID int64, id int) error {
	if id <= 0 {
		return errors.New("некорректный ID задачи")
	}
	return s.storage.CompleteTask(chatID, id)
}
