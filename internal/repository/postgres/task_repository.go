package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	query := `
		INSERT INTO tasks (title, description, status, created_at, updated_at, due_date, recurrence, parent_task_id, is_template)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, title, description, status, created_at, updated_at, due_date, recurrence, parent_task_id, is_template
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status,
		task.CreatedAt, task.UpdatedAt,
		task.DueDate, task.Recurrence, task.ParentTaskID, task.IsTemplate,
	)
	return scanTask(row)
}

// Массовое создание
func (r *Repository) CreateBatch(ctx context.Context, tasks []taskdomain.Task) ([]taskdomain.Task, error) {
	if len(tasks) == 0 {
		return []taskdomain.Task{}, nil
	}

	created := make([]taskdomain.Task, 0, len(tasks))

	for _, task := range tasks {
		createdTask, err := r.Create(ctx, &task)
		if err != nil {
			return nil, fmt.Errorf("failed to create batch task: %w", err)
		}
		created = append(created, *createdTask)
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	query := `
		SELECT id, title, description, status, created_at, updated_at, due_date, recurrence, parent_task_id, is_template
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return task, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	query := `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4,
			due_date = $5
		WHERE id = $6
		RETURNING id, title, description, status, created_at, updated_at, due_date, recurrence, parent_task_id, is_template
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status,
		task.UpdatedAt, task.DueDate, task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	query := `
		SELECT id, title, description, status, created_at, updated_at, due_date, recurrence, parent_task_id, is_template
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func scanTask(scanner interface {
	Scan(dest ...interface{}) error
}) (*taskdomain.Task, error) {
	var (
		task         taskdomain.Task
		status       string
		dueDate      *time.Time
		recurrence   *taskdomain.Recurrence
		parentTaskID *int64
		isTemplate   bool
	)

	err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
		&dueDate,
		&recurrence, // Это должно работать теперь
		&parentTaskID,
		&isTemplate,
	)
	if err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.DueDate = dueDate
	task.Recurrence = recurrence
	task.ParentTaskID = parentTaskID
	task.IsTemplate = isTemplate

	return &task, nil
}
