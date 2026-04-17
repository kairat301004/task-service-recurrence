package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo      Repository
	generator *RecurrenceGenerator
	now       func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:      repo,
		generator: NewRecurrenceGenerator(),
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) ([]taskdomain.Task, error) {
	normalized, err := s.validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	// Создаем шаблон задачи
	template := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		DueDate:     normalized.DueDate,
		Recurrence:  normalized.Recurrence,
		IsTemplate:  normalized.Recurrence != nil,
	}
	now := s.now()
	template.CreatedAt = now
	template.UpdatedAt = now

	createdTemplate, err := s.repo.Create(ctx, template)
	if err != nil {
		return nil, err
	}

	if input.Recurrence == nil {
		return []taskdomain.Task{*createdTemplate}, nil
	}

	from := now
	to := now.AddDate(0, 0, 30)

	if input.Recurrence.EndDate != nil {
		to = *input.Recurrence.EndDate
		if to.Sub(now).Hours()/24 > 90 {
			to = now.AddDate(0, 0, 90)
		}
	}

	generated := s.generator.GenerateTasks(*createdTemplate, from, to)

	if len(generated) > 0 {
		createdTasks, err := s.repo.CreateBatch(ctx, generated)
		if err != nil {
			return nil, err
		}
		result := []taskdomain.Task{*createdTemplate}
		result = append(result, createdTasks...)
		return result, nil
	}

	return []taskdomain.Task{*createdTemplate}, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := s.validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		DueDate:     normalized.DueDate,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// Вспомогательные методы валидации
func (s *Service) validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	// Валидация периодичности
	if input.Recurrence != nil {
		if err := input.Recurrence.Validate(); err != nil {
			return CreateInput{}, fmt.Errorf("%w: %v", ErrInvalidRecurrence, err)
		}
	}

	return input, nil
}

func (s *Service) validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}
