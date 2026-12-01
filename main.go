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
	//为什么 100 次对应 10ms？
	//因为：{1秒}/{100}=0.01秒=10ms
	//也就是说，正常情况下，每次操作之间间隔约 10ms。
	//第 1 次
	//获得许可，执行任务
	//等待约 10ms
	//第 2 次
	//获得许可，执行任务
	//等待约 10ms
	//第 3 次
	//获得许可，执行任务
	return func(c *gin.Context) {
		//取水滴，rl.Take()：获取限流器安排的时间点。
		//限流器安排的执行时间，是不是晚于当前时间？大于0，还没到安排的执行时间，取不出东西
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

//漏桶算法（Leaky Bucket）请求处理速度比较平稳，不容易出现突然的流量高峰。
//可以把它想象成一个水桶：
//- 请求不断进入水桶。
//- 水桶按照固定速度处理请求。
//- 请求太多，水桶装满后，新请求就会被拒绝。

//令牌桶算法（Token Bucket）允许一定程度的突发流量，同时控制长期平均请求速率。
//桶容量 b 决定了最多能积攒多少令牌，也就决定了突发能力。
//令牌生成速率 r 决定了长期平均允许的请求速率。
//可以把它想象成一个发放令牌的机器：
//- 系统按照固定速度生成令牌。
//- 请求到来时，需要拿到一个令牌。
//- 有令牌就允许请求通过。
//- 没有令牌就等待或者拒绝。


//对比		漏桶			令牌桶
//流量控制	平稳输出		允许突发
//是否允许突发请求	通常不允许	允许
//处理速度	固定或受控	可以短时间快速通过
//流量高峰	排队或拒绝	消耗积累的令牌
//适合场景	需要平稳处理的任务	API 接口限流

//业务场景	推荐算法	原因
//用户登录接口	令牌桶	允许正常用户短时间内连续操作，同时限制频率
//短信发送接口	令牌桶或其他频率限制方案	防止短时间大量发送
//消息队列消费	漏桶	控制消费速度，避免下游服务压力过大
