package main

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// kv is what the app keeps between requests: login transactions, sessions,
// refresh locks and seen DPoP proofs. Redis in production, so every
// instance sees the same state; a map in one process on a development
// machine only.
type kv interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	// GetDel reads and removes a key in one step, so two requests can never
	// both consume it.
	GetDel(ctx context.Context, key string) ([]byte, error)
	// SetNX sets a key only if it is absent, reporting whether it did.
	SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error)
	Del(ctx context.Context, key string) error
	// DelIf removes a key only while it still holds value: a lock is
	// released only by whoever took it.
	DelIf(ctx context.Context, key string, value []byte) error
}

// errMissing is a key that is absent or has expired.
var errMissing = errors.New("not found")

type redisKV struct{ client *redis.Client }

func newRedisKV(ctx context.Context, url string) (*redisKV, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return &redisKV{client: client}, nil
}

func (r *redisKV) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *redisKV) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := r.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, errMissing
	}
	return value, err
}

func (r *redisKV) GetDel(ctx context.Context, key string) ([]byte, error) {
	value, err := r.client.GetDel(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, errMissing
	}
	return value, err
}

func (r *redisKV) SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error) {
	return r.client.SetNX(ctx, key, value, ttl).Result()
}

func (r *redisKV) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// delIf compares and deletes in one step on the Redis server.
var delIf = redis.NewScript(`if redis.call("GET", KEYS[1]) == ARGV[1] then return redis.call("DEL", KEYS[1]) end return 0`)

func (r *redisKV) DelIf(ctx context.Context, key string, value []byte) error {
	return delIf.Run(ctx, r.client, []string{key}, value).Err()
}

// memoryKV is for one process on a development machine: it is lost on
// restart and not shared between instances.
type memoryKV struct {
	mu      sync.Mutex
	entries map[string]memoryEntry
}

type memoryEntry struct {
	value   []byte
	expires time.Time
}

func newMemoryKV() *memoryKV { return &memoryKV{entries: map[string]memoryEntry{}} }

func (m *memoryKV) live(key string) (memoryEntry, bool) {
	entry, ok := m.entries[key]
	if ok && time.Now().After(entry.expires) {
		delete(m.entries, key)
		return memoryEntry{}, false
	}
	return entry, ok
}

func (m *memoryKV) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[key] = memoryEntry{value: value, expires: time.Now().Add(ttl)}
	return nil
}

func (m *memoryKV) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry, ok := m.live(key); ok {
		return entry.value, nil
	}
	return nil, errMissing
}

func (m *memoryKV) GetDel(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.live(key)
	if !ok {
		return nil, errMissing
	}
	delete(m.entries, key)
	return entry.value, nil
}

func (m *memoryKV) SetNX(_ context.Context, key string, value []byte, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.live(key); ok {
		return false, nil
	}
	m.entries[key] = memoryEntry{value: value, expires: time.Now().Add(ttl)}
	return true, nil
}

func (m *memoryKV) Del(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entries, key)
	return nil
}

func (m *memoryKV) DelIf(_ context.Context, key string, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if entry, ok := m.live(key); ok && string(entry.value) == string(value) {
		delete(m.entries, key)
	}
	return nil
}
