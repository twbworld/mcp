package initialize

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/internal/mall"
	modelCommon "gitee.com/taoJie_1/mall-mcp/model/common"
	"gitee.com/taoJie_1/mall-mcp/router"
	"gitee.com/taoJie_1/mall-mcp/service"
	"gitee.com/taoJie_1/mall-mcp/service/admin"
	"gitee.com/taoJie_1/mall-mcp/service/common"
	"gitee.com/taoJie_1/mall-mcp/service/user"
	"gitee.com/taoJie_1/mall-mcp/task"
	"gitee.com/taoJie_1/mall-mcp/utils"
	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/sync/errgroup"
)

var server *http.Server

// Start 负责初始化并启动所有服务，包括 MCP 服务器和 Gin HTTP 服务器。
func (i *Initializer) Start(startTime time.Time) {
	mallClient, err := mall.NewClient(global.Config.Mall)
	if err != nil {
		global.Log.Fatalf("初始化商城客户端失败: %v", err)
	}
	service.Service.CommonServiceGroup = common.NewServiceGroup()
	service.Service.UserServiceGroup = user.NewServiceGroup(mallClient)
	service.Service.AdminServiceGroup = admin.NewServiceGroup()

	i.mcpServer = InitMCP()

	taskManager := task.NewManager()
	i.StartSystem(taskManager)

	initGinServer(i.mcpServer)

	go startServer()

	go notifyAgents()

	logStartupInfo(startTime)

	waitForShutdown()
}

// 日志初始化
func (i *Initializer) InitLogger() {
	ginfile, err := i.setupLogFile(global.Config.GinLogPath)
	if err != nil {
		// 在此处使用 Fatalf 是合适的，因为如果Gin日志无法初始化，服务继续运行可能会隐藏问题。
		global.Log.Fatalf("初始化Gin日志失败: %v", err)
	}

	if global.Config.Debug {
		// 调试模式下，日志同时输出到文件和标准输出
		gin.DefaultWriter = io.MultiWriter(os.Stdout, ginfile)
	} else {
		// 发布模式下，日志只输出到文件
		gin.DefaultWriter = ginfile
	}

	// 错误日志总是输出到文件和标准错误，便于问题排查
	gin.DefaultErrorWriter = io.MultiWriter(os.Stderr, ginfile)
	//将日志写入文件时不需要控制台颜色
	gin.DisableConsoleColor()
}

// 初始化 Gin 服务器
func initGinServer(mcpServer *mcp.Server) {
	mode := gin.ReleaseMode
	if global.Config.Debug {
		mode = gin.DebugMode
	}
	gin.SetMode(mode)

	ginServer := gin.New()
	// 使用 gin.Logger() 和 gin.Recovery() 中间件来替代 gin.Default()
	ginServer.Use(gin.Logger(), gin.Recovery())

	router.Start(ginServer, mcpServer)

	ginServer.ForwardedByClientIP = true

	server = &http.Server{
		Addr:    global.Config.GinAddr,
		Handler: ginServer,
	}
}

// 启动HTTP服务器
func startServer() {
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		global.Log.Panic("服务出错[isjfio]: ", err.Error()) //外部并不能捕获Panic
	}
}

// 记录启动信息
func logStartupInfo(startTime time.Time) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	global.Log.Infof("服务已启动, 版本: %s, 耗时: %v, Go: %s, 端口: %s, 模式: %s, PID: %d, 内存: %gMiB", global.Version, time.Since(startTime), runtime.Version(), global.Config.GinAddr, gin.Mode(), syscall.Getpid(), utils.NumberFormat(float32(m.Alloc)/1024/1024))
}

// 阻塞并等待关闭信号(ctrl+C)
func waitForShutdown() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done() //阻塞等待

	//来到这 证明有关闭指令,将进行平滑优雅关闭服务

	global.Log.Infof("程序关闭中..., port: %s, pid: %d", global.Config.GinAddr, syscall.Getpid())

	shutdownServer()
}

// 平滑关闭服务器
func shutdownServer() {
	//给程序最多5秒处理余下请求
	timeoutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	//关闭监听端口
	if err := server.Shutdown(timeoutCtx); err != nil {
		global.Log.Panicln("服务关闭出错[oijojiud]", err)
	}
	global.Log.Infoln("服务退出成功")
}

// notifyAgents 向配置的 Webhook URL 发送通知，告知 MCP 能力已更新。
func notifyAgents() {
	// 给予一点延迟，确保服务完全就绪
	time.Sleep(2 * time.Second)

	urls := global.Config.Mcp.WebhookUrls
	if len(urls) == 0 {
		return
	}

	global.Log.Infof("准备通知 %d 个 Agent 刷新 MCP 能力...", len(urls))

	jsonPayload, err := json.Marshal(modelCommon.NotifyResponse{
		Name: global.Config.ProjectName,
	})
	if err != nil {
		global.Log.Errorf("创建 webhook payload 失败: %v", err)
		return
	}

	eg, ctx := errgroup.WithContext(context.Background())
	client := &http.Client{Timeout: 10 * time.Second}

	for _, url := range urls {
		currentURL := url // 避免闭包陷阱
		eg.Go(func() error {
			req, err := http.NewRequestWithContext(ctx, "POST", currentURL, bytes.NewBuffer(jsonPayload))
			if err != nil {
				global.Log.Warnf("创建到 %s 的 webhook 请求失败: %v", currentURL, err)
				return nil // 不中断其他请求
			}
			req.Header.Set("Content-Type", "application/json")

			resp, err := client.Do(req)
			if err != nil {
				global.Log.Warnf("发送 webhook 到 %s 失败: %v", currentURL, err)
				return nil // 不中断其他请求
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				global.Log.Infof("成功通知 Agent: %s", currentURL)
			} else {
				global.Log.Warnf("通知 Agent %s 返回非成功状态码: %d", currentURL, resp.StatusCode)
			}
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		global.Log.Errorf("等待 webhook 通知完成时出错: %v", err)
	}
}
