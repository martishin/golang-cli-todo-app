package todo

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) AddTask(desc string) (Task, error) {
	task, err := s.store.Create(desc)

	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func (s *Service) GetTaskByID(id int) (Task, error) {
	return s.store.GetByID(id)
}

func (s *Service) GetAllTasks() ([]Task, error) {
	return s.store.GetAll()
}

func (s *Service) UpdateDescription(id int, desc string) error {
	return s.updateTaskByID(id, TaskUpdate{Description: desc})
}

func (s *Service) CompleteTask(id int) error {
	return s.updateTaskByID(id, TaskUpdate{IsCompleted: true})
}

func (s *Service) DeleteTask(id int) error {
	return s.updateTaskByID(id, TaskUpdate{IsDeleted: true})
}

func (s *Service) updateTaskByID(id int, update TaskUpdate) error {
	return s.store.Update(id, update)
}
