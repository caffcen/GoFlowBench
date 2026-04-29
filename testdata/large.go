package taskqueue

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
)

// Priority represents the urgency level of a task.
type Priority int

const (
	Low    Priority = 0
	Medium Priority = 1
	High   Priority = 2
)

// Status represents the lifecycle state of a task.
type Status int

const (
	Pending    Status = 0
	InProgress Status = 1
	Completed  Status = 2
	Failed     Status = 3
	Cancelled  Status = 4
)

// Task represents a unit of work in the queue.
type Task struct {
	ID          string
	Name        string
	Description string
	Priority    Priority
	Status      Status
	CreatedAt   time.Time
	StartedAt   time.Time
	CompletedAt time.Time
	RetryCount  int
	MaxRetries  int
	Tags        []string
	Metadata    map[string]string
	Dependencies []string
}

// NewTask creates a task with default values.
func NewTask(name, description string, priority Priority) *Task {
	return &Task{
		ID:          generateID(),
		Name:        name,
		Description: description,
		Priority:    priority,
		Status:      Pending,
		CreatedAt:   time.Now(),
		MaxRetries:  3,
		Tags:        make([]string, 0),
		Metadata:    make(map[string]string),
		Dependencies: make([]string, 0),
	}
}

func generateID() string {
	return fmt.Sprintf("task_%d_%d", time.Now().UnixNano(), rand.Intn(10000))
}

// AddTag adds a tag to the task.
func (t *Task) AddTag(tag string) {
	for _, existing := range t.Tags {
		if existing == tag {
			return
		}
	}
	t.Tags = append(t.Tags, tag)
}

// HasTag checks if the task has a specific tag.
func (t *Task) HasTag(tag string) bool {
	for _, existing := range t.Tags {
		if existing == tag {
			return true
		}
	}
	return false
}

// SetMetadata sets a metadata key-value pair.
func (t *Task) SetMetadata(key, value string) {
	t.Metadata[key] = value
}

// GetMetadata retrieves a metadata value by key.
func (t *Task) GetMetadata(key string) (string, bool) {
	val, ok := t.Metadata[key]
	return val, ok
}

// IsRetryable checks if the task can be retried.
func (t *Task) IsRetryable() bool {
	return t.Status == Failed && t.RetryCount < t.MaxRetries
}

// Duration returns how long the task took to complete.
func (t *Task) Duration() time.Duration {
	if t.CompletedAt.IsZero() || t.StartedAt.IsZero() {
		return 0
	}
	return t.CompletedAt.Sub(t.StartedAt)
}

// String returns a human-readable representation of the task.
func (t *Task) String() string {
	return fmt.Sprintf("[%s] %s (priority=%d, status=%d)", t.ID, t.Name, t.Priority, t.Status)
}

// TaskQueue manages a collection of tasks with thread-safe access.
type TaskQueue struct {
	mu    sync.RWMutex
	tasks map[string]*Task
	order []string
}

// NewTaskQueue creates an empty task queue.
func NewTaskQueue() *TaskQueue {
	return &TaskQueue{
		tasks: make(map[string]*Task),
		order: make([]string, 0),
	}
}

// Add inserts a task into the queue.
func (q *TaskQueue) Add(task *Task) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if _, exists := q.tasks[task.ID]; exists {
		return fmt.Errorf("task %s already exists", task.ID)
	}

	q.tasks[task.ID] = task
	q.order = append(q.order, task.ID)
	return nil
}

// Get retrieves a task by ID.
func (q *TaskQueue) Get(id string) (*Task, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()

	task, exists := q.tasks[id]
	if !exists {
		return nil, fmt.Errorf("task %s not found", id)
	}
	return task, nil
}

// Remove deletes a task from the queue.
func (q *TaskQueue) Remove(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if _, exists := q.tasks[id]; !exists {
		return fmt.Errorf("task %s not found", id)
	}

	delete(q.tasks, id)
	newOrder := make([]string, 0, len(q.order)-1)
	for _, oid := range q.order {
		if oid != id {
			newOrder = append(newOrder, oid)
		}
	}
	q.order = newOrder
	return nil
}

// Len returns the number of tasks in the queue.
func (q *TaskQueue) Len() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.tasks)
}

// ListByPriority returns tasks sorted by priority (high first).
func (q *TaskQueue) ListByPriority() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	result := make([]*Task, 0, len(q.tasks))
	for _, task := range q.tasks {
		result = append(result, task)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Priority > result[j].Priority
	})

	return result
}

// ListByStatus filters tasks by status.
func (q *TaskQueue) ListByStatus(status Status) []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	result := make([]*Task, 0)
	for _, task := range q.tasks {
		if task.Status == status {
			result = append(result, task)
		}
	}
	return result
}

// ListByTag filters tasks by tag.
func (q *TaskQueue) ListByTag(tag string) []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	result := make([]*Task, 0)
	for _, task := range q.tasks {
		if task.HasTag(tag) {
			result = append(result, task)
		}
	}
	return result
}

// Start marks a task as in-progress.
func (q *TaskQueue) Start(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	task, exists := q.tasks[id]
	if !exists {
		return fmt.Errorf("task %s not found", id)
	}
	if task.Status != Pending {
		return fmt.Errorf("task %s is not pending (status=%d)", id, task.Status)
	}

	task.Status = InProgress
	task.StartedAt = time.Now()
	return nil
}

// Complete marks a task as completed.
func (q *TaskQueue) Complete(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	task, exists := q.tasks[id]
	if !exists {
		return fmt.Errorf("task %s not found", id)
	}
	if task.Status != InProgress {
		return fmt.Errorf("task %s is not in progress", id)
	}

	task.Status = Completed
	task.CompletedAt = time.Now()
	return nil
}

// Fail marks a task as failed and increments the retry counter.
func (q *TaskQueue) Fail(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	task, exists := q.tasks[id]
	if !exists {
		return fmt.Errorf("task %s not found", id)
	}

	task.Status = Failed
	task.RetryCount++
	return nil
}

// Retry resets a failed task to pending if retries remain.
func (q *TaskQueue) Retry(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	task, exists := q.tasks[id]
	if !exists {
		return fmt.Errorf("task %s not found", id)
	}

	if !task.IsRetryable() {
		return fmt.Errorf("task %s is not retryable (retries=%d/%d)", id, task.RetryCount, task.MaxRetries)
	}

	task.Status = Pending
	return nil
}

// Cancel marks a task as cancelled.
func (q *TaskQueue) Cancel(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	task, exists := q.tasks[id]
	if !exists {
		return fmt.Errorf("task %s not found", id)
	}

	task.Status = Cancelled
	return nil
}

// NextPending returns the highest-priority pending task.
func (q *TaskQueue) NextPending() *Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	var best *Task
	for _, task := range q.tasks {
		if task.Status != Pending {
			continue
		}
		if best == nil || task.Priority > best.Priority {
			best = task
		}
	}
	return best
}

// Stats returns queue statistics.
func (q *TaskQueue) Stats() map[string]int {
	q.mu.RLock()
	defer q.mu.RUnlock()

	stats := map[string]int{
		"total":       len(q.tasks),
		"pending":     0,
		"in_progress": 0,
		"completed":   0,
		"failed":      0,
		"cancelled":   0,
	}

	for _, task := range q.tasks {
		switch task.Status {
		case Pending:
			stats["pending"]++
		case InProgress:
			stats["in_progress"]++
		case Completed:
			stats["completed"]++
		case Failed:
			stats["failed"]++
		case Cancelled:
			stats["cancelled"]++
		}
	}

	return stats
}

// Summary returns a formatted summary string.
func (q *TaskQueue) Summary() string {
	stats := q.Stats()
	return fmt.Sprintf(
		"Queue: %d total | %d pending | %d in-progress | %d completed | %d failed | %d cancelled",
		stats["total"], stats["pending"], stats["in_progress"],
		stats["completed"], stats["failed"], stats["cancelled"],
	)
}

// Search finds tasks whose name or description contains the query.
func (q *TaskQueue) Search(query string) []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	lower := strings.ToLower(query)
	result := make([]*Task, 0)
	for _, task := range q.tasks {
		if strings.Contains(strings.ToLower(task.Name), lower) ||
			strings.Contains(strings.ToLower(task.Description), lower) {
			result = append(result, task)
		}
	}
	return result
}

// Validate checks that all task dependencies exist in the queue.
func (q *TaskQueue) Validate() []error {
	q.mu.RLock()
	defer q.mu.RUnlock()

	var errs []error
	for _, task := range q.tasks {
		for _, dep := range task.Dependencies {
			if _, exists := q.tasks[dep]; !exists {
				errs = append(errs, fmt.Errorf("task %s depends on missing task %s", task.ID, dep))
			}
		}
	}
	return errs
}

// Batch creates multiple tasks at once.
func (q *TaskQueue) Batch(names []string, priority Priority) ([]*Task, error) {
	tasks := make([]*Task, 0, len(names))
	for _, name := range names {
		task := NewTask(name, "Batch-created task", priority)
		if err := q.Add(task); err != nil {
			return tasks, fmt.Errorf("batch add %s: %w", name, err)
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

// PurgeCompleted removes all completed tasks from the queue.
func (q *TaskQueue) PurgeCompleted() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	count := 0
	newOrder := make([]string, 0)
	for _, id := range q.order {
		task := q.tasks[id]
		if task.Status == Completed {
			delete(q.tasks, id)
			count++
		} else {
			newOrder = append(newOrder, id)
		}
	}
	q.order = newOrder
	return count
}

func unusedUtility() string {
	return "this function is never called"
}

func anotherUnused(x int) int {
	return x * 2
}

func processItems(items []string) ([]string, error) {
	if len(items) == 0 {
		return nil, errors.New("no items to process")
	}
	result := make([]string, len(items))
	for i, item := range items {
		result[i] = strings.TrimSpace(item)
	}
	return result, nil
}
