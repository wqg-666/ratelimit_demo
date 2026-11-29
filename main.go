package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	ratelimit1 "go.uber.org/ratelimit" //漏桶

	ratelimit2 "github.com/juju/ratelimit" //令牌桶
)

func pingHandler(c *gin.Context) {
	c.String(http.StatusOK, "pong")
}
func heiHandler(c *gin.Context) {
	c.String(http.StatusOK, "hello")
}

// 基于漏桶的限流中间件1
func rateLimit1() func(ctx *gin.Context) {
	//返回的函数接收一个 *gin.Context 参数。
	//也就是说，它返回的是一个 Gin 中间件函数。
	//生成一个限流器,
	//写在return外面，因为这样可以让所有请求共享同一个限流器。
	rl := ratelimit1.New(100)
	//表示每秒最多安排100个操作执行。
	//那么限流器会按照大约10ms的间隔安排执行时间：
	return func(c *gin.Context) {
		//取水滴，rl.Take()：获取限流器安排的时间点。
		//限流器安排的执行时间，是不是晚于当前时间？大于0，还没到安排的执行时间
		if rl.Take().Sub(time.Now()) > 0 {
			c.String(http.StatusOK, "rate limit...")
			c.Abort()
			return
		}
		c.Next()
	}
}

// 基于令牌桶的限流中间件2
func rateLimit2(fillInterval time.Duration, cap int64) func(ctx *gin.Context) {
	rl := ratelimit2.NewBucket(fillInterval, cap) //写在返回函数的外面，意味着所有请求共享同一个令牌桶。
	return func(c *gin.Context) {
		//rl.Take()//这一次可以欠账
		//rl.TakeAvailable()//不可以欠账。有令牌才会取出令牌
		if rl.TakeAvailable(1) == 1 { //此次取到令牌
			c.Next()
			return
		}
		c.String(http.StatusOK, "rate limit...")
		c.Abort()
	}
}
func main() {
	r := gin.Default()
	r.GET("/ping", rateLimit1(), pingHandler)
	//fillInterval：每隔多长时间往桶里放入令牌。cap：令牌桶的最大容量，也就是最多能存放多少个令牌。
	r.GET("/hei", rateLimit2(2*time.Second, 1), heiHandler)
	r.Run()
}
