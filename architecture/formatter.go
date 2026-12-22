package architecture

import "realm1-task-api/models"

type TaskFormatter interface {
	Format(task models.Task) string
}

type PlainTextFormatter struct{}

func (PlainTextFormatter) Format(task models.Task) string {
	return task.Title + ": " + task.Description
}

type CompactFormatter struct{}

func (CompactFormatter) Format(task models.Task) string {
	if task.Completed {
		return "[done] " + task.Title
	}
	return "[todo] " + task.Title
}

func FormatTask(formatter TaskFormatter, task models.Task) string {
	return formatter.Format(task)
}
