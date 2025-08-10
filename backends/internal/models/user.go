package models

import (
	"time"
)

// User ユーザー情報を表す構造体
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int32     `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest ユーザー作成リクエスト
type CreateUserRequest struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Age   int32  `json:"age" validate:"required,min=0,max=150"`
}

// UpdateUserRequest ユーザー更新リクエスト
type UpdateUserRequest struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty" validate:"omitempty,email"`
	Age   int32  `json:"age,omitempty" validate:"omitempty,min=0,max=150"`
}

// UserRepository ユーザーリポジトリのインターフェース
type UserRepository interface {
	Create(user *User) error
	GetByID(id string) (*User, error)
	Update(id string, updates *UpdateUserRequest) (*User, error)
	Delete(id string) error
	List(page, limit int32) ([]*User, int32, error)
}
