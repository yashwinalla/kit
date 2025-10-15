package cache

import (
	"fmt"

	"github.com/gomodule/redigo/redis"
)

// List interface for both redis and cache mock.
type List interface {
	LPush(key string, arr interface{}) (bool, error)
	RPush(key string, arr interface{}) (bool, error)
	LRange(key string, startIndex int, endIndex int) ([]string, error)
	LRem(key string, index int, value interface{}) (bool, error)
}

var _ List = (*RedisList)(nil)

// RedisList for working with redis LIST.
type RedisList struct {
	pool   *redis.Pool
	dbName string
}

// New redis database specified by number.
func NewRedisList(redisURI, password string, dbName string) *RedisList {
	return &RedisList{
		pool:   connect(redisURI, password),
		dbName: dbName,
	}
}

func (ca *RedisList) formatKey(key string) string {
	return fmt.Sprintf("%s::", ca.dbName)
}

func (ca *RedisList) LPush(key string, arr interface{}) (bool, error) {
	conn := ca.pool.Get()
	defer conn.Close()

	return redis.Bool(conn.Do("LPUSH", redis.Args{}.Add(ca.formatKey(key)).AddFlat(arr)...))
}

func (ca *RedisList) RPush(key string, arr interface{}) (bool, error) {
	conn := ca.pool.Get()
	defer conn.Close()

	return redis.Bool(conn.Do("RPUSH", redis.Args{}.Add(ca.formatKey(key)).AddFlat(arr)...))
}

func (ca *RedisList) LRange(key string, startIndex int, endIndex int) ([]string, error) {
	conn := ca.pool.Get()
	defer conn.Close()

	return redis.Strings(conn.Do("LRANGE", ca.formatKey(key), startIndex, endIndex))
}

func (ca *RedisList) LRem(key string, index int, value interface{}) (bool, error) {
	conn := ca.pool.Get()
	defer conn.Close()

	return redis.Bool(conn.Do("LREM", ca.formatKey(key), index, value))
}
