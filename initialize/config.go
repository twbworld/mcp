package initialize

import (
	"flag"
	"fmt"
	"strings"
	"sync"
	"time"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/model/config"
	"github.com/fsnotify/fsnotify"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

var (
	Conf string
	Act  string
)

func init() {
	flag.StringVar(&Conf, "c", "", "choose config file.")
	flag.StringVar(&Act, "a", "", `行为,默认为空,即启动服务; "clear": 清除过期数据;`)
}

// New 创建一个新的初始化器，并加载配置文件
func New() *Initializer {
	var configPath string
	if gin.Mode() != gin.TestMode {
		flag.Parse()
		if Conf != "" {
			configPath = Conf
		}
	}
	if configPath == "" {
		configPath = `config.yaml`
	}

	// 将 Initializer 实例创建提前
	i := &Initializer{}

	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		panic("读取配置失败[u9ij]: " + configPath + err.Error())
	}

	// --- 为热重载引入Debounce(防抖)机制 ---
	var (
		debounceTimer *time.Timer
		debounceMutex sync.Mutex
	)
	const debounceDuration = 500 * time.Millisecond

	v.WatchConfig()
	v.OnConfigChange(func(e fsnotify.Event) {
		debounceMutex.Lock()
		defer debounceMutex.Unlock()

		// 如果已有计时器，则重置它
		if debounceTimer != nil {
			debounceTimer.Stop()
		}
		// 启动一个新的计时器，在持续时间内如果没有新事件，则执行重载
		debounceTimer = time.AfterFunc(debounceDuration, func() {
			fmt.Println("配置文件变化[djiads] (Debounced): ", e.Name)

			// 读锁
			global.ConfigLock.RLock()
			oldConfig := global.Config.DeepCopy()
			global.ConfigLock.RUnlock()

			// 反序列化到临时对象，避免直接污染全局变量
			tmpConfig := &config.Config{}
			if err := v.Unmarshal(tmpConfig); err != nil {
				fmt.Println("热加载配置文件反序列化失败:", err)
				return
			}

			handleConfig(tmpConfig)

			// 安全替换全局配置 (写锁)
			global.ConfigLock.Lock()
			// 替换指针的内容;注意: 这里不能直接 global.Config = tmpConfig，因为其他地方可能持有了旧指针
			*global.Config = *tmpConfig
			global.ConfigLock.Unlock()

			// 调用新的处理函数来处理配置变更
			i.HandleConfigChange(oldConfig, global.Config)
		})
	})

	if err := v.Unmarshal(global.Config); err != nil {
		panic("出错[dhfal]: " + err.Error())
	}

	handleConfig(global.Config)

	return i
}

// handleConfig 处理和设置配置的默认值
func handleConfig(c *config.Config) {
	c.StaticDir = strings.TrimRight(c.StaticDir, "/")

	if c.ProjectName == "" {
		c.ProjectName = "mall-mcp"
	}
	if c.GinAddr == "" {
		c.GinAddr = ":80"
	}
	if c.StaticDir == "" {
		c.StaticDir = "static"
	}
	if c.GinLogPath == "" {
		c.GinLogPath = "log/gin.log"
	}
	if c.RunLogPath == "" {
		c.RunLogPath = "log/run.log"
	}
	if c.LogRetentionDays == 0 {
		c.LogRetentionDays = 7
	}
	if c.Tz == "" {
		c.Tz = "Asia/Shanghai"
	}
	if len(c.Cors) == 0 {
		c.Cors = []string{"*"}
	}
	if c.Database.Type == "" {
		c.Database.Type = "sqlite"
	}
	if c.Database.SqlitePath == "" {
		c.Database.SqlitePath = "data.db"
	}
	if c.Redis.Addr == "" {
		c.Redis.Addr = "127.0.0.1:6379"
	}
	if c.Redis.Password == "" {
		c.Redis.Password = ""
	}
	if c.Redis.DB == 0 {
		c.Redis.DB = 0
	}
	if c.Redis.LockExpiry == 0 {
		c.Redis.LockExpiry = 30
	}
	if c.Redis.CacheDefaultExpiry == 0 {
		c.Redis.CacheDefaultExpiry = 3600
	}
	if c.Mall.Url == "" {
		c.Mall.Url = "http://127.0.0.1"
	}
	if c.Mall.Timeout == 0 {
		c.Mall.Timeout = 10
	}
	if c.Mcp.Stream.DelayMs == 0 {
		c.Mcp.Stream.DelayMs = 50
	}
	if c.Mcp.WebhookUrls == nil {
		c.Mcp.WebhookUrls = []string{}
	}
}
