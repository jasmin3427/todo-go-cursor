package usecase

import (
	"context"
	"fmt"
	"strings"

	"cursor-sample/ent"
	"cursor-sample/internal/repository"

	"go.uber.org/zap"
)

// TodoUsecase defines the interface for todo business logic
type TodoUsecase interface {
	CreateTodo(ctx context.Context, title, description string) (*ent.Todo, error)
	GetTodoByID(ctx context.Context, id int) (*ent.Todo, error)
	GetTodos(ctx context.Context, limit, offset int) ([]*ent.Todo, error)
	UpdateTodo(ctx context.Context, id int, title, description *string, completed *bool) (*ent.Todo, error)
	DeleteTodo(ctx context.Context, id int) error
	GetCompletedTodos(ctx context.Context, limit, offset int) ([]*ent.Todo, error)
	GetPendingTodos(ctx context.Context, limit, offset int) ([]*ent.Todo, error)
	GetTodoCount(ctx context.Context) (int, error)
	CompleteTodo(ctx context.Context, id int) (*ent.Todo, error)
	UncompleteTodo(ctx context.Context, id int) (*ent.Todo, error)
}

// todoUsecase implements TodoUsecase
type todoUsecase struct {
	todoRepo repository.TodoRepository
}

// NewTodoUsecase creates a new todo usecase
func NewTodoUsecase(todoRepo repository.TodoRepository) TodoUsecase {
	return &todoUsecase{
		todoRepo: todoRepo,
	}
}

// CreateTodo creates a new todo with business logic validation
func (u *todoUsecase) CreateTodo(ctx context.Context, title, description string) (*ent.Todo, error) {
	zap.L().Debug("Creating todo", zap.String("title", title))

	// Validate title
	if err := u.validateTitle(title); err != nil {
		zap.L().Warn("Title validation failed", zap.Error(err))
		return nil, err
	}

	// Validate description length
	if err := u.validateDescription(description); err != nil {
		zap.L().Warn("Description validation failed", zap.Error(err))
		return nil, err
	}

	// Trim whitespace
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	// Create todo
	todo, err := u.todoRepo.Create(ctx, title, description)
	if err != nil {
		zap.L().Error("Failed to create todo", zap.Error(err))
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}

	zap.L().Info("Todo created successfully", zap.Int("id", todo.ID), zap.String("title", todo.Title))
	return todo, nil
}

// GetTodoByID retrieves a todo by ID
func (u *todoUsecase) GetTodoByID(ctx context.Context, id int) (*ent.Todo, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid todo id: %d", id)
	}

	todo, err := u.todoRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	return todo, nil
}

// GetTodos retrieves todos with pagination and business logic
func (u *todoUsecase) GetTodos(ctx context.Context, limit, offset int) ([]*ent.Todo, error) {
	// Validate pagination parameters
	if err := u.validatePagination(limit, offset); err != nil {
		return nil, err
	}

	todos, err := u.todoRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}

	return todos, nil
}

// UpdateTodo updates a todo with business logic validation
func (u *todoUsecase) UpdateTodo(ctx context.Context, id int, title, description *string, completed *bool) (*ent.Todo, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid todo id: %d", id)
	}

	// Validate title if provided
	if title != nil {
		if err := u.validateTitle(*title); err != nil {
			return nil, err
		}
		*title = strings.TrimSpace(*title)
	}

	// Validate description if provided
	if description != nil {
		if err := u.validateDescription(*description); err != nil {
			return nil, err
		}
		*description = strings.TrimSpace(*description)
	}

	// Check if todo exists
	_, err := u.todoRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("todo not found: %w", err)
	}

	// Update todo
	todo, err := u.todoRepo.Update(ctx, id, title, description, completed)
	if err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}

	return todo, nil
}

// DeleteTodo deletes a todo
func (u *todoUsecase) DeleteTodo(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid todo id: %d", id)
	}

	// Check if todo exists
	_, err := u.todoRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("todo not found: %w", err)
	}

	// Delete todo
	err = u.todoRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	return nil
}

// GetCompletedTodos retrieves completed todos
func (u *todoUsecase) GetCompletedTodos(ctx context.Context, limit, offset int) ([]*ent.Todo, error) {
	if err := u.validatePagination(limit, offset); err != nil {
		return nil, err
	}

	todos, err := u.todoRepo.GetCompleted(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get completed todos: %w", err)
	}

	return todos, nil
}

// GetPendingTodos retrieves pending todos
func (u *todoUsecase) GetPendingTodos(ctx context.Context, limit, offset int) ([]*ent.Todo, error) {
	if err := u.validatePagination(limit, offset); err != nil {
		return nil, err
	}

	todos, err := u.todoRepo.GetPending(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending todos: %w", err)
	}

	return todos, nil
}

// GetTodoCount returns the total number of todos
func (u *todoUsecase) GetTodoCount(ctx context.Context) (int, error) {
	count, err := u.todoRepo.Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count todos: %w", err)
	}

	return count, nil
}

// CompleteTodo marks a todo as completed
func (u *todoUsecase) CompleteTodo(ctx context.Context, id int) (*ent.Todo, error) {
	completed := true
	return u.UpdateTodo(ctx, id, nil, nil, &completed)
}

// UncompleteTodo marks a todo as not completed
func (u *todoUsecase) UncompleteTodo(ctx context.Context, id int) (*ent.Todo, error) {
	completed := false
	return u.UpdateTodo(ctx, id, nil, nil, &completed)
}

// validateTitle validates todo title
func (u *todoUsecase) validateTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("title cannot be empty")
	}
	if len(title) > 255 {
		return fmt.Errorf("title cannot exceed 255 characters")
	}
	return nil
}

// validateDescription validates todo description
func (u *todoUsecase) validateDescription(description string) error {
	if len(description) > 10000 {
		return fmt.Errorf("description cannot exceed 10000 characters")
	}
	return nil
}

// validatePagination validates pagination parameters
func (u *todoUsecase) validatePagination(limit, offset int) error {
	if limit < 0 {
		return fmt.Errorf("limit cannot be negative")
	}
	if limit > 100 {
		return fmt.Errorf("limit cannot exceed 100")
	}
	if offset < 0 {
		return fmt.Errorf("offset cannot be negative")
	}
	return nil
}
