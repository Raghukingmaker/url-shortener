package cache

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Raghukingmaker/url-shortener/model"
	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

type Config struct {
	Host         string
	Port         string
	Password     string
	DB           int
	UseTLS       bool
	PoolSize     int
	MinIdleConns int
	ConnTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	TTL          time.Duration
}

func NewCache(cfg Config) (*Cache, error) {
	options := &redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
		DialTimeout:  cfg.ConnTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	if !cfg.UseTLS {
		options.TLSConfig = nil
	}

	client := redis.NewClient(options)

	// Test connection with retry
	var err error
	for i := 0; i < 3; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = client.Ping(ctx).Err()
		cancel()
		if err == nil {
			break
		}
		time.Sleep(time.Second * time.Duration(i+1))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis after 3 attempts: %v", err)
	}

	return &Cache{
		client: client,
		ttl:    cfg.TTL,
	}, nil
}

func (c *Cache) Get(ctx context.Context, key string) (*model.URL, error) {
	data, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var url model.URL
	if err := json.Unmarshal([]byte(data), &url); err != nil {
		return nil, err
	}

	return &url, nil
}

func (c *Cache) Set(ctx context.Context, key string, url *model.URL, exp time.Duration) error {
	data, err := json.Marshal(url)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, key, data, exp).Err()
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

func (c *Cache) Close() error {
	return c.client.Close()
}
