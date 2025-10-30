package initialize

import (
	"gitee.com/taoJie_1/mall-mcp/global"
	"gitee.com/taoJie_1/mall-mcp/service"
	"gitee.com/taoJie_1/mall-mcp/task"
)

// loadData 加载业务所需数据
func (i *Initializer) loadData(taskManager *task.Manager) {
	service.Service.UserServiceGroup.OpenAPIService.InitSpecs()
	global.Log.Info("OpenAPI 规范已加载到内存")
}
