package paste

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
)

const (
	idsListKey = "paste:ids"
	counterKey = "paste:counter"
	batchSize  = 1000
)

type pasteIdPool struct {
	mu     sync.Mutex
	ids    []string
	client *redis.Client
}

var (
	poolInstance *pasteIdPool
	poolOnce     sync.Once
)

func getPasteIdPool(client *redis.Client) *pasteIdPool {
	poolOnce.Do(func() {
		poolInstance = &pasteIdPool{client: client}
	})
	return poolInstance
}

func (p *pasteIdPool) next() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.ids) == 0 {
		ids, err := p.client.LPopCount(context.Background(), idsListKey, batchSize).Result()
		if err != nil || len(ids) == 0 {
			return ""
		}
		p.ids = ids
	}

	id := p.ids[0]
	p.ids = p.ids[1:]
	return id
}

type RedisPasteGateway struct {
	pool *pasteIdPool
}

func NewRedisPasteGateway(client *redis.Client) *RedisPasteGateway {
	return &RedisPasteGateway{pool: getPasteIdPool(client)}
}

func (g *RedisPasteGateway) GetId() string {
	return g.pool.next()
}

func (g *RedisPasteGateway) SaveIds(ids []string) error {
	values := make([]any, len(ids))
	for i, id := range ids {
		values[i] = id
	}
	return g.pool.client.RPush(context.Background(), idsListKey, values...).Err()
}

func (g *RedisPasteGateway) GetCounter() (*string, error) {
	val, err := g.pool.client.Get(context.Background(), counterKey).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &val, nil
}

func (g *RedisPasteGateway) SaveCounter(counter string) error {
	return g.pool.client.Set(context.Background(), counterKey, counter, 0).Err()
}

