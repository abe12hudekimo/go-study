package repository

import (
	"fmt"
	"sync"
	"time"

	"go-study/internal/models"
)

// MemoryUserRepository メモリベースのユーザーリポジトリ
type MemoryUserRepository struct {
	users map[string]*models.User
	mutex sync.RWMutex
}

// NewMemoryUserRepository 新しいメモリユーザーリポジトリを作成
func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{
		users: make(map[string]*models.User),
	}
}

// Create ユーザーを作成
func (r *MemoryUserRepository) Create(user *models.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// IDの生成（実際のプロジェクトではUUIDを使用）
	user.ID = fmt.Sprintf("user_%d", len(r.users)+1)
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	r.users[user.ID] = user
	return nil
}

// GetByID IDでユーザーを取得
func (r *MemoryUserRepository) GetByID(id string) (*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", id)
	}

	return user, nil
}

// Update ユーザーを更新
func (r *MemoryUserRepository) Update(id string, updates *models.UpdateUserRequest) (*models.User, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	user, exists := r.users[id]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", id)
	}

	// フィールドの更新
	if updates.Name != "" {
		user.Name = updates.Name
	}
	if updates.Email != "" {
		user.Email = updates.Email
	}
	if updates.Age > 0 {
		user.Age = updates.Age
	}

	user.UpdatedAt = time.Now()
	return user, nil
}

// Delete ユーザーを削除
func (r *MemoryUserRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.users[id]; !exists {
		return fmt.Errorf("user not found: %s", id)
	}

	delete(r.users, id)
	return nil
}

// List ユーザー一覧を取得
func (r *MemoryUserRepository) List(page, limit int32) ([]*models.User, int32, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	total := int32(len(r.users))
	if total == 0 {
		return []*models.User{}, 0, nil
	}

	// ページネーション処理
	start := (page - 1) * limit
	if start >= total {
		return []*models.User{}, total, nil
	}

	end := start + limit
	if end > total {
		end = total
	}

	// ユーザーリストの作成
	userList := make([]*models.User, 0, end-start)
	userArray := make([]*models.User, 0, total)
	for _, user := range r.users {
		userArray = append(userArray, user)
	}

	// 簡単なソート（ID順）
	for i := start; i < end; i++ {
		userList = append(userList, userArray[i])
	}

	return userList, total, nil
}
