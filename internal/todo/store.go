package todo

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

type Store interface {
	Create(string) (Task, error)
	GetByID(int) (Task, error)
	GetAll() ([]Task, error)
	Update(int, TaskUpdate) error
	Close() error
}

type CSVStore struct {
	file   *os.File
	tasks  []Task
	nextID int
}

func NewCSVStore(path string) (*CSVStore, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", path, err)
	}

	r := csv.NewReader(f)
	var tasks []Task

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("failed to read file %s: %w", path, err)
		}

		if len(rec) != 5 {
			_ = f.Close()
			return nil, fmt.Errorf("invalid record %s in file %s: %w", rec, path, err)
		}

		id, err := strconv.Atoi(rec[0])
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("failed to parse id from file %s: %w", path, err)
		}

		createdAt, err := time.Parse(time.RFC3339, rec[2])
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("failed to parse created_at from file %s: %w", path, err)
		}

		isCompleted, err := strconv.ParseBool(rec[3])
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("failed to parse is_completed from file %s: %w", path, err)
		}

		isDeleted, err := strconv.ParseBool(rec[4])
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("failed to parse is_deleted from file %s: %w", path, err)
		}

		t := Task{
			ID:          id,
			Description: rec[1],
			CreatedAt:   createdAt,
			IsCompleted: isCompleted,
			IsDeleted:   isDeleted,
		}
		tasks = append(tasks, t)
	}

	nextID := len(tasks)

	return &CSVStore{
		file:   f,
		tasks:  tasks,
		nextID: nextID,
	}, nil
}

func (s *CSVStore) Create(desc string) (Task, error) {
	t := Task{
		ID:          s.nextID,
		Description: desc,
		CreatedAt:   time.Now(),
		IsCompleted: false,
		IsDeleted:   false,
	}
	s.nextID++

	s.tasks = append(s.tasks, t)

	if err := s.persist(); err != nil {
		return Task{}, err
	}

	return t, nil
}

func (s *CSVStore) GetByID(id int) (Task, error) {
	if id >= len(s.tasks) {
		return Task{}, fmt.Errorf("task with id %d not found", id)
	}

	return s.tasks[id], nil
}

func (s *CSVStore) GetAll() ([]Task, error) {
	tasks := make([]Task, len(s.tasks))
	copy(tasks, s.tasks)
	return tasks, nil
}

func (s *CSVStore) Update(id int, update TaskUpdate) error {
	if id >= len(s.tasks) {
		return fmt.Errorf("task with id %d not found", id)
	}

	task := s.tasks[id]

	if update.Description != "" {
		task.Description = update.Description
	}

	// supports only false->true flip for isComplete, isDelete
	if update.IsCompleted {
		task.IsCompleted = true
	}
	if update.IsDeleted {
		task.IsDeleted = true
	}

	s.tasks[id] = task
	return s.persist()
}

func (s *CSVStore) Close() error {
	return s.file.Close()
}

func (s *CSVStore) persist() error {
	if err := s.file.Truncate(0); err != nil {
		return err
	}

	if _, err := s.file.Seek(0, 0); err != nil {
		return err
	}

	w := csv.NewWriter(s.file)

	for _, t := range s.tasks {
		row := []string{
			strconv.Itoa(t.ID),
			t.Description,
			t.CreatedAt.Format(time.RFC3339),
			strconv.FormatBool(t.IsCompleted),
			strconv.FormatBool(t.IsDeleted),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}
