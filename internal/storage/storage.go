package storage

import (
	"calmhead/internal/model"
	"errors"
	"sync"
)

type Storage struct {
	mu   sync.RWMutex
	data map[int64][]model.Task
}

func NewStorage() *Storage {
	return &Storage{
		data: make(map[int64][]model.Task),
	}
}

// GetTasks возвращает список задач по ID пользователя
func (s *Storage) GetTasks(chatID int64) []model.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := s.data[chatID]
	copied := make([]model.Task, len(tasks))
	copy(copied, tasks)
	return copied
}

// DeleteTask удаляет конкретную задачу по ID
func (s *Storage) DeleteTask(chatID int64, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks := s.data[chatID]
	for i, t := range tasks {
		if t.ID == id {
			s.data[chatID] = append(tasks[:i], tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("задача не найдена")
}

// AddTask генерирует ID и добавляет задачу
func (s *Storage) AddTask(chatID int64, text string) model.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks := s.data[chatID]

	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	newTask := model.Task{
		ID:   maxID + 1,
		Text: text,
		Done: false,
	}

	s.data[chatID] = append(tasks, newTask)
	return newTask
}

// CompleteTask меняет статус задачи на true
func (s *Storage) CompleteTask(chatID int64, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tasks := s.data[chatID]
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Done = true
			s.data[chatID] = tasks
			return nil
		}
	}
	return errors.New("задача не найдена")
}