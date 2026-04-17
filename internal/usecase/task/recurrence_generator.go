package task

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type RecurrenceGenerator struct{}

func NewRecurrenceGenerator() *RecurrenceGenerator {
	return &RecurrenceGenerator{}
}

// GenerateTasks создает экземпляры задач на период от from до to
func (g *RecurrenceGenerator) GenerateTasks(template taskdomain.Task, from, to time.Time) []taskdomain.Task {
	if template.Recurrence == nil {
		return nil
	}

	var tasks []taskdomain.Task
	dates := g.getDatesForRecurrence(*template.Recurrence, from, to)

	for _, date := range dates {
		task := template
		task.ID = 0 // новый ID при вставке
		task.DueDate = &date
		task.ParentTaskID = &template.ID
		task.IsTemplate = false
		task.CreatedAt = time.Now().UTC()
		task.UpdatedAt = time.Now().UTC()
		tasks = append(tasks, task)
	}
	return tasks
}

func (g *RecurrenceGenerator) getDatesForRecurrence(r taskdomain.Recurrence, from, to time.Time) []time.Time {
	var dates []time.Time

	switch r.Type {
	case taskdomain.RecurrenceDaily:
		for d := from; !d.After(to); d = d.AddDate(0, 0, r.Interval) {
			dates = append(dates, d)
		}

	case taskdomain.RecurrenceMonthly:
		for d := from; !d.After(to); d = d.AddDate(0, 1, 0) {
			// Создаем дату с нужным днем месяца
			date := time.Date(d.Year(), d.Month(), r.DayOfMonth, 0, 0, 0, 0, d.Location())
			// Если получившаяся дата раньше текущей - берем следующий месяц
			if date.Before(d) {
				date = date.AddDate(0, 1, 0)
			}
			if !date.After(to) {
				dates = append(dates, date)
			}
		}

	case taskdomain.RecurrenceSpecific:
		for _, d := range r.SpecificDates {
			if (d.After(from) || d.Equal(from)) && (d.Before(to) || d.Equal(to)) {
				dates = append(dates, d)
			}
		}

	case taskdomain.RecurrenceEvenOdd:
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			day := d.Day()
			if (r.EvenOddType == "even" && day%2 == 0) || (r.EvenOddType == "odd" && day%2 != 0) {
				dates = append(dates, d)
			}
		}
	}

	// Ограничиваем EndDate если задано
	if r.EndDate != nil {
		filtered := []time.Time{}
		for _, d := range dates {
			if !d.After(*r.EndDate) {
				filtered = append(filtered, d)
			}
		}
		dates = filtered
	}

	return dates
}
