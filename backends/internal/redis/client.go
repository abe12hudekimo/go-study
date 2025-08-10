package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Client Redisクライアントの構造体
type Client struct {
	client *redis.Client
}

// Config Redis接続設定
type Config struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// NewClient 新しいRedisクライアントを作成
func NewClient(config *Config) *Client {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Host, config.Port),
		Password: config.Password,
		DB:       config.DB,
	})

	return &Client{
		client: client,
	}
}

// Ping Redis接続の確認
func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Set キーと値を設定
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

// Get キーから値を取得
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

// Del キーを削除
func (c *Client) Del(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// Exists キーの存在確認
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Exists(ctx, keys...).Result()
}

// Close クライアントを閉じる
func (c *Client) Close() error {
	return c.client.Close()
}
