package repository

import (
	"context"
	"fmt"

	"cursor-sample/ent"
	"cursor-sample/ent/todo"
)

// TodoRepository defines the interface for todo operations
type TodoRepository interface {
	Create(ctx context.Context, title, description string) (*ent.Todo, error)
	GetByID(ctx context.Context, id int) (*ent.Todo, error)
	GetAll(ctx context.Context, limit, offset int) ([]*ent.Todo, error)
	Update(ctx context.Context, id int, title, description *string, completed *bool) (*ent.Todo, error)
	Delete(ctx context.Context, id int) error
	GetCompleted(ctx context.Context, limit, offset int) ([]*ent.Todo, error)
	GetPending(ctx context.Context, limit, offset int) ([]*ent.Todo, error)
	Count(ctx context.Context) (int, error)
}

// todoRepository implements TodoRepository
type todoRepository struct {
	client *ent.Client
}

// NewTodoRepository creates a new todo repository
func NewTodoRepository(client *ent.Client) TodoRepository {
	return &todoRepository{
		client: client,
	}
}

// Create creates a new todo
func (r *todoRepository) Create(ctx context.Context, title, description string) (*ent.Todo, error) {
	todo, err := r.client.Todo.
		Create().
		SetTitle(title).
		SetNillableDescription(&description).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}
	return todo, nil
}

// GetByID retrieves a todo by ID
func (r *todoRepository) GetByID(ctx context.Context, id int) (*ent.Todo, error) {
	todo, err := r.client.Todo.
		Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo by id %d: %w", id, err)
	}
	return todo, nil
}

// GetAll retrieves all todos with pagination
func (r *todoRepository) GetAll(ctx context.Context, limit, offset int) ([]*ent.Todo, error) {
	todos, err := r.client.Todo.
		Query().
		Order(ent.Asc(todo.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}
	return todos, nil
}

// Update updates a todo
func (r *todoRepository) Update(ctx context.Context, id int, title, description *string, completed *bool) (*ent.Todo, error) {
	update := r.client.Todo.UpdateOneID(id)

	if title != nil {
		update = update.SetTitle(*title)
	}
	if description != nil {
		update = update.SetNillableDescription(description)
	}
	if completed != nil {
		update = update.SetCompleted(*completed)
	}

	todo, err := update.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update todo %d: %w", id, err)
	}
	return todo, nil
}

// Delete deletes a todo
func (r *todoRepository) Delete(ctx context.Context, id int) error {
	err := r.client.Todo.
		DeleteOneID(id).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete todo %d: %w", id, err)
	}
	return nil
}

// GetCompleted retrieves completed todos with pagination
func (r *todoRepository) GetCompleted(ctx context.Context, limit, offset int) ([]*ent.Todo, error) {
	todos, err := r.client.Todo.
		Query().
		Where(todo.Completed(true)).
		Order(ent.Asc(todo.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get completed todos: %w", err)
	}
	return todos, nil
}

// GetPending retrieves pending todos with pagination
func (r *todoRepository) GetPending(ctx context.Context, limit, offset int) ([]*ent.Todo, error) {
	todos, err := r.client.Todo.
		Query().
		Where(todo.Completed(false)).
		Order(ent.Asc(todo.FieldCreatedAt)).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending todos: %w", err)
	}
	return todos, nil
}

// Count returns the total number of todos
func (r *todoRepository) Count(ctx context.Context) (int, error) {
	count, err := r.client.Todo.
		Query().
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count todos: %w", err)
	}
	return count, nil
}
