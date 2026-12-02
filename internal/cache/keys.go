package cache

import (
	"context"
	"strings"
)

// KeyNames are the keys under this server's prefix that contain fragment,
// without the prefix: for tests that check what Redis holds.
func (c *Cache) KeyNames(ctx context.Context, fragment string) ([]string, error) {
	var names []string
	iter := c.client.Scan(ctx, 0, c.prefix+"*", 500).Iterator()
	for iter.Next(ctx) {
		if name := strings.TrimPrefix(iter.Val(), c.prefix); strings.Contains(name, fragment) {
			names = append(names, name)
		}
	}
	return names, iter.Err()
}

// Flush removes every key under this server's prefix in this database. The
// generation counters go too, which is safe only with nothing else running:
// tests use it to read again what they wrote behind the server's back.
func (c *Cache) Flush(ctx context.Context) error {
	if c == nil {
		return nil
	}

	iter := c.client.Scan(ctx, 0, c.prefix+"*", 500).Iterator()
	var batch []string
	for iter.Next(ctx) {
		if batch = append(batch, iter.Val()); len(batch) == 500 {
			if err := c.client.Unlink(ctx, batch...).Err(); err != nil {
				return err
			}
			batch = batch[:0]
		}
	}
	if err := iter.Err(); err != nil || len(batch) == 0 {
		return err
	}
	return c.client.Unlink(ctx, batch...).Err()
}
