package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Queue struct {
	client *redis.Client
	name   string
}

func NewQueue(client *redis.Client, name string) *Queue {
	return &Queue{
		client: client,
		name:   name,
	}
}

// Push adds a job to the queue
func (q *Queue) Push(ctx context.Context, data interface{}) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return q.client.RPush(ctx, q.name, payload).Err()
}

// Pop retrieves and removes a job from the queue
func (q *Queue) Pop(ctx context.Context, dest interface{}) error {
	result, err := q.client.BLPop(ctx, 0, q.name).Result()
	if err != nil {
		return err
	}

	if len(result) < 2 {
		return nil
	}

	return json.Unmarshal([]byte(result[1]), dest)
}

// PopWithTimeout retrieves and removes a job with timeout
func (q *Queue) PopWithTimeout(ctx context.Context, timeout time.Duration, dest interface{}) error {
	result, err := q.client.BLPop(ctx, timeout, q.name).Result()
	if err != nil {
		return err
	}

	if len(result) < 2 {
		return nil
	}

	return json.Unmarshal([]byte(result[1]), dest)
}

// Size returns the number of jobs in the queue
func (q *Queue) Size(ctx context.Context) (int64, error) {
	return q.client.LLen(ctx, q.name).Result()
}

// Clear removes all jobs from the queue
func (q *Queue) Clear(ctx context.Context) error {
	return q.client.Del(ctx, q.name).Err()
}
