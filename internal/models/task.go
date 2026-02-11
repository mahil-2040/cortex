package models

import "time"

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusBlocked    TaskStatus = "blocked"
	StatusDone       TaskStatus = "done"
)

// Task is the core domain entity for Cortex.
type Task struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Status        TaskStatus `json:"status"`
	Priority      int        `json:"priority"` // calculated score 0-100
	Deadline      *time.Time `json:"deadline,omitempty"`
	EstimatedTime float64    `json:"estimated_time"` // hours
	ActualTime    float64    `json:"actual_time"`    // hours, for learning
	Tags          []string   `json:"tags"`
	ParentTaskID  string     `json:"parent_task_id,omitempty"`
	Dependencies  []string   `json:"dependencies"`
	ContextLinks  []string   `json:"context_links"` // GitHub URLs, email IDs, Slack links
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

// TaskContext holds external source information linked to a task.
type TaskContext struct {
	TaskID        string `json:"task_id"`
	SourceType    string `json:"source_type"` // github, slack, gmail
	SourceID      string `json:"source_id"`
	SourceURL     string `json:"source_url"`
	ExtractedData string `json:"extracted_data"` // JSON blob
}
