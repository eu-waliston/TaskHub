package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        int       `json:"id"`
	UUID      uuid.UUID `json:"uuid"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Task struct {
	ID          int       `json:"id"`
	UUID        uuid.UUID `json:"uuid"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	DueDate     time.Time `json:"due_date"`
	CreatedBy   int       `json:"created_by"`
	AssignedTo  *int      `json:"assigned_to,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Joined fields
	CreatedByUser   *User `json:"created_by_user,omitempty"`
	AssignedToUser  *User `json:"assigned_to_user,omitempty"`
}

type TaskComment struct {
	ID        int       `json:"id"`
	UUID      uuid.UUID `json:"uuid"`
	TaskID    int       `json:"task_id"`
	UserID    int       `json:"user_id"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
	
	// Joined fields
	User *User `json:"user,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type CreateTaskRequest struct {
	Title       string    `json:"title" validate:"required,min=3,max=255"`
	Description string    `json:"description" validate:"max=1000"`
	Status      string    `json:"status" validate:"oneof=pending in_progress completed"`
	Priority    string    `json:"priority" validate:"oneof=low medium high"`
	DueDate     time.Time `json:"due_date"`
	AssignedTo  *int      `json:"assigned_to"`
}

type UpdateTaskRequest struct {
	Title       *string    `json:"title" validate:"omitempty,min=3,max=255"`
	Description *string    `json:"description" validate:"omitempty,max=1000"`
	Status      *string    `json:"status" validate:"omitempty,oneof=pending in_progress completed"`
	Priority    *string    `json:"priority" validate:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date"`
	AssignedTo  *int       `json:"assigned_to"`
}

type CreateCommentRequest struct {
	Comment string `json:"comment" validate:"required,min=1,max=500"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}