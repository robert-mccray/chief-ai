package adapters

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/robert-mccray/chief-ai/orchestrator/internal/ports"
)

// RedisQueue implements ports.TaskQueue using Redis Streams
type RedisQueue struct {
	client *redis.Client
}

// NewRedisQueue initializes the connection to the local cluster Redis
func NewRedisQueue() *RedisQueue {
	// Connects to the internal k3s service DNS
	rdb := redis.NewClient(&redis.Options{
		//Addr:     "redis.chief-ai.svc.cluster.local:6379", 
		Addr:     "localhost:6379",
		Password: "", 
		DB:       0,
	})
	return &RedisQueue{client: rdb}
}

func (r *RedisQueue) Enqueue(ctx context.Context, queueName string, task ports.Task) error {
	payload, err := json.Marshal(task)
	if err != nil {
		return err
	}

	// XADD pushes the task into a Redis Stream
	_, err = r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: queueName,
		Values: map[string]interface{}{"task_data": payload},
	}).Result()
	
	return err
}

func (r *RedisQueue) Dequeue(ctx context.Context, queueName string) (*ports.Task, error) {
	// XREAD reads the next available message from the stream. Blocking for 2 seconds.
	streams, err := r.client.XRead(ctx, &redis.XReadArgs{
		Streams: []string{queueName, "0"},
		Count:   1,
		Block:   2 * time.Second,
	}).Result()

	if err == redis.Nil || len(streams) == 0 {
		return nil, nil // No tasks right now
	} else if err != nil {
		return nil, err
	}

	message := streams[0].Messages[0]
	taskData := message.Values["task_data"].(string)

	var task ports.Task
	if err := json.Unmarshal([]byte(taskData), &task); err != nil {
		return nil, err
	}

	// We temporarily store the Redis message ID in the Task ID so we can Ack it later
	task.ID = message.ID 
	return &task, nil
}

func (r *RedisQueue) Ack(ctx context.Context, taskID string) error {
	// In a real consumer group, you would XACK here. 
	// For this local loop, we will just delete the message so it isn't read again.
	_, err := r.client.XDel(ctx, "tasks", taskID).Result()
	return err
}