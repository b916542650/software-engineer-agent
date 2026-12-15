package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

// Store 持久化存储接口
type Store interface {
	SaveProfile(ctx context.Context, profile *UserProfile) error
	LoadProfile(ctx context.Context, userID string) (*UserProfile, error)
	SaveSession(ctx context.Context, sessionID string, data []byte, ttl time.Duration) error
	LoadSession(ctx context.Context, sessionID string) ([]byte, error)
}

// RedisStore 基于 Redis 的会话缓存 + 用户画像存储
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore 创建 Redis 存储
func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

// SaveProfile 保存用户画像到 Redis
func (s *RedisStore) SaveProfile(ctx context.Context, profile *UserProfile) error {
	data, err := json.Marshal(profile)
	if err != nil {
		return fmt.Errorf("redis_store: marshal profile: %w", err)
	}
	return s.client.Set(ctx, profileKey(profile.UserID), data, 0).Err()
}

// LoadProfile 从 Redis 加载用户画像
func (s *RedisStore) LoadProfile(ctx context.Context, userID string) (*UserProfile, error) {
	data, err := s.client.Get(ctx, profileKey(userID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("redis_store: load profile: %w", err)
	}

	profile := &UserProfile{}
	if err := json.Unmarshal(data, profile); err != nil {
		return nil, fmt.Errorf("redis_store: unmarshal profile: %w", err)
	}
	return profile, nil
}

// SaveSession 保存会话数据到 Redis
func (s *RedisStore) SaveSession(ctx context.Context, sessionID string, data []byte, ttl time.Duration) error {
	return s.client.Set(ctx, sessionKey(sessionID), data, ttl).Err()
}

// LoadSession 从 Redis 加载会话数据
func (s *RedisStore) LoadSession(ctx context.Context, sessionID string) ([]byte, error) {
	data, err := s.client.Get(ctx, sessionKey(sessionID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("redis_store: load session: %w", err)
	}
	return data, nil
}

func profileKey(userID string) string {
	return fmt.Sprintf("interview:profile:%s", userID)
}

func sessionKey(sessionID string) string {
	return fmt.Sprintf("interview:session:%s", sessionID)
}

func fileHashKey(userID, filename string) string {
	return fmt.Sprintf("interview:file_hash:%s:%s", userID, filename)
}
