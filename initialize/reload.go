package initialize

import (
	"context"
	"reflect"
	"strings"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	"gitee.com/taoJie_1/mall-mcp/model/config"
	"gitee.com/taoJie_1/mall-mcp/service"
	"gitee.com/taoJie_1/mall-mcp/service/user"
	"golang.org/x/sync/errgroup"
)

// HandleConfigChange 检测配置变化并安全地、并发地重载相关服务
func (i *Initializer) HandleConfigChange(oldConfig, newConfig *config.Config) {
	i.reloadLock.Lock()
	defer i.reloadLock.Unlock()

	var restartNeeded []string

	// --- 1. 检查不可热重载的高风险配置 ---
	if !reflect.DeepEqual(oldConfig.Database, newConfig.Database) {
		restartNeeded = append(restartNeeded, "database")
	}
	if oldConfig.GinAddr != newConfig.GinAddr {
		restartNeeded = append(restartNeeded, "gin_addr")
	}
	if oldConfig.GinLogPath != newConfig.GinLogPath || oldConfig.RunLogPath != newConfig.RunLogPath {
		restartNeeded = append(restartNeeded, "log_path")
	}

	// 检查MCP流式配置的变更，此项变更需要重启服务才能生效
	if !reflect.DeepEqual(oldConfig.Mcp.Stream, newConfig.Mcp.Stream) {
		restartNeeded = append(restartNeeded, "mcp.stream")
	}

	// --- 2. 并发执行可安全热重载的任务 ---
	eg, _ := errgroup.WithContext(context.Background())

	// 时区重载
	if oldConfig.Tz != newConfig.Tz {
		eg.Go(func() error {
			if err := i.InitTz(); err != nil {
				global.Log.Errorf("热重载时区失败: %v", err)
				return err
			}
			return nil
		})
	}

	// Redis客户端重载
	if !reflect.DeepEqual(oldConfig.Redis, newConfig.Redis) {
		eg.Go(func() error {
			if err := i.redisClose(); err != nil {
				global.Log.Warnf("关闭旧Redis客户端失败: %v", err)
			}
			if err := i.initRedis(); err != nil {
				global.Log.Errorf("热重载Redis客户端失败: %v", err)
				return err
			}
			return nil
		})
	}

	// Mall客户端重载
	if !reflect.DeepEqual(oldConfig.Mall, newConfig.Mall) {
		eg.Go(func() error {
			mallClient, err := mall.NewClient(newConfig.Mall)
			if err != nil {
				global.Log.Errorf("热重载Mall客户端失败: %v", err)
				return err
			}
			service.Service.UserServiceGroup = user.NewServiceGroup(mallClient)
			return nil
		})
	}

	// 检查MCP配置或项目名称的变更，如果变化则通知Agent
	if !reflect.DeepEqual(oldConfig.Mcp, newConfig.Mcp) || oldConfig.ProjectName != newConfig.ProjectName {
		eg.Go(func() error {
			notifyAgents()
			return nil
		})
	}

	// 数据库服务重载 (高风险操作，请谨慎使用)
	if !reflect.DeepEqual(oldConfig.Database, newConfig.Database) {
		// eg.Go(func() error {
		// 	global.Log.Warn("检测到数据库配置变更，将执行高风险的热重载操作...")
		// 	if err := i.dbClose(); err != nil {
		// 		// 此处错误可能是非致命的（例如旧连接已失效），记录警告即可
		// 		global.Log.Warnf("关闭旧数据库连接失败: %v", err)
		// 	}
		// 	if err := i.dbStart(); err != nil {
		// 		global.Log.Errorf("热重载数据库失败: %v", err)
		// 		// 数据库重载失败是严重问题，应中断并返回错误
		// 		return err
		// 	}
		// 	return nil
		// })
	}

	if err := eg.Wait(); err != nil {
		global.Log.Errorf("并发热重载过程中发生错误: %v", err)
	}

	// --- 3. 如果有需要重启的变更，发出统一警告 ---
	if len(restartNeeded) > 0 {
		global.Log.Warnf("检测到存在需要 重启服务 才能生效的配置变更: [%s]。", strings.Join(restartNeeded, ", "))
	}

	global.Log.Info("配置变更处理完成")
}
