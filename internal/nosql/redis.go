package nosql

import(
	"github.com/redis/go-redis/v9"
	"fmt"
	"os"
	"context"
)

// Estado global mutável
// É interessante mudar isso depois

var redisDB *redis.Client
var noSQLContext = context.Background()

func InitRedis() {
	redisDB = redis.NewClient(&redis.Options{
            Addr: os.Getenv("REDIS_URL"),
	})
	fmt.Println("Successfully connected to Redis")
}

func getDB() *redis.Client {
	return redisDB
}

func getContext() context.Context {
	return noSQLContext
}
