package global

import (
	"context"
	"sync"
	"time"

	"gitee.com/taoJie_1/mall-mcp/internal/redis"
	"gitee.com/taoJie_1/mall-mcp/model/config"
	"github.com/sirupsen/logrus"
)

// 全局变量
// 业务逻辑禁止修改
var (
	Version     string
	ConfigLock  sync.RWMutex
	Config      *config.Config = new(config.Config) //指针类型, 给与其内存空间
	Log         *logrus.Logger
	Tz          *time.Location
	RedisClient redis.Service
)

type CannedResponsesMap struct {
	sync.RWMutex
	Data map[string]string
}

// ActiveTasksMap 用于存储正在进行的异步任务的取消函数
type ActiveTasksMap struct {
	sync.RWMutex
	Data map[uint]context.CancelFunc
}
