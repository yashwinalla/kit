package cache

import (
	"fmt"

	"github.com/gomodule/redigo/redis"
)

// Dict interface for both redis and cache mock.
type Dict interface {
	Get(key string) (string, error)
	Set(key string, value string, ttl int) error
	Delete(key string) error
	Exists(key string) (bool, error)
}

var _ Dict = (*RedisDict)(nil)

// RedisDict for key value pairs.
type RedisDict struct {
	pool   *redis.Pool
	dbName string
}

// NewRedisDict redis database specified by number.
func NewRedisDict(redisURI, password string, dbName string) *RedisDict {
	return &RedisDict{
		pool:   connect(redisURI, password),
		dbName: dbName,
	}
}

func (ca *RedisDict) formatKey(key string) string {
	return fmt.Sprintf("%s::", ca.dbName)
}

// Get data from the cache using key.
func (ca *RedisDict) Get(key string) (string, error) {
	conn := ca.pool.Get()
	defer conn.Close()

	return redis.String(conn.Do("GET", ca.formatKey(key)))
}

// Set data in the cache using key, value and TTL. Pass ttl -1 for no-expiration.
func (ca *RedisDict) Set(key string, value string, ttl int) error {
	conn := ca.pool.Get()
	defer conn.Close()

	if ttl > 0 {
		_, err := conn.Do("SETEX", ca.formatKey(key), ttl, value)
		if err != nil {
			return err
		}
		return nil
	}

	_, err := redis.String(conn.Do("SET", ca.formatKey(key), value))
	return err
}

// Delete data from the cache using key.
func (ca *RedisDict) Delete(key string) error {
	conn := ca.pool.Get()
	defer conn.Close()

	_, err := conn.Do("DEL", ca.formatKey(key))
	return err
}

// Exists checks if key exists.
func (ca *RedisDict) Exists(key string) (bool, error) {
	conn := ca.pool.Get()
	defer conn.Close()

	return redis.Bool(conn.Do("EXISTS", ca.formatKey(key)))
}
