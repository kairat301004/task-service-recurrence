package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID           int64       `json:"id"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Status       Status      `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	DueDate      *time.Time  `json:"due_date,omitempty"`       // дата выполнения
	Recurrence   *Recurrence `json:"recurrence,omitempty"`     // настройки периодичности
	ParentTaskID *int64      `json:"parent_task_id,omitempty"` // ссылка на шаблон
	IsTemplate   bool        `json:"is_template,omitempty"`    // флаг шаблона
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
