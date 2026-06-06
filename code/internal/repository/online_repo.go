package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type OnlineRepository struct {
	client    *redis.Client
	keyPrefix string
	ttl       time.Duration
}

func NewOnlineRepository(client *redis.Client, keyPrefix string, ttlSeconds int) *OnlineRepository {
	if ttlSeconds <= 0 {
		ttlSeconds = 60
	}
	return &OnlineRepository{
		client:    client,
		keyPrefix: keyPrefix,
		ttl:       time.Duration(ttlSeconds) * time.Second,
	}
}

func (r *OnlineRepository) MarkOnline(ctx context.Context, userID uint64, nodeID string) error {
	userIDText := strconv.FormatUint(userID, 10)
	pipe := r.client.Pipeline()
	pipe.Set(ctx, r.onlineUserKey(userID), nodeID, r.ttl)
	pipe.SAdd(ctx, r.onlineNodeKey(nodeID), userIDText)
	pipe.Expire(ctx, r.onlineNodeKey(nodeID), r.ttl*2)
	_, err := pipe.Exec(ctx)
	return err
}

func (r *OnlineRepository) Refresh(ctx context.Context, userID uint64) error {
	return r.client.Expire(ctx, r.onlineUserKey(userID), r.ttl).Err()
}

func (r *OnlineRepository) MarkOffline(ctx context.Context, userID uint64, nodeID string) error {
	userIDText := strconv.FormatUint(userID, 10)
	script := redis.NewScript(`
local current = redis.call("GET", KEYS[1])
if current == ARGV[1] then
  redis.call("DEL", KEYS[1])
end
return redis.call("SREM", KEYS[2], ARGV[2])
`)
	return script.Run(ctx, r.client, []string{r.onlineUserKey(userID), r.onlineNodeKey(nodeID)}, nodeID, userIDText).Err()
}

func (r *OnlineRepository) NodeForUser(ctx context.Context, userID uint64) (string, error) {
	nodeID, err := r.client.Get(ctx, r.onlineUserKey(userID)).Result()
	if err == redis.Nil {
		return "", nil
	}
	return nodeID, err
}

func (r *OnlineRepository) onlineUserKey(userID uint64) string {
	return r.keyPrefix + "online:user:" + strconv.FormatUint(userID, 10)
}

func (r *OnlineRepository) onlineNodeKey(nodeID string) string {
	return r.keyPrefix + "online:node:" + nodeID
}
