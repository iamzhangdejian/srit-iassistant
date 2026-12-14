package licenser

import (
	"sync/atomic"

	"github.com/Tencent/WeKnora/internal/license"
)

// 进程内的授权快照。
//
// 存在的理由：HTTP 层的功能位检查靠中间件，但**工具调用不在 HTTP 里**——
// 智能体在进程内直接调 MCP / 浏览器工具，中间件管不到。没有这份快照，
// 授权过期后「管理接口 403、对话照旧调外部服务」就会自相矛盾。
//
// 快照由 Service.Status() 每次判定后刷新（每个请求都会走到），
// 因此过期降级最多滞后一个判定周期，不会出现长期「过期但能用」。
var latest atomic.Pointer[license.Evaluation]

func publish(ev license.Evaluation) {
	cp := ev
	latest.Store(&cp)
}

// FeatureGranted 判断当前授权是否授予某个功能位。
//
// 默认放行：没有初始化任何授权服务（非 OEM 构建、单元测试）时不制造额外约束。
// 一旦有服务把「未授权 / 过期」的判定写进快照，对应能力即被关闭。
func FeatureGranted(f license.Feature) bool {
	ev := latest.Load()
	if ev == nil {
		return true
	}
	if ev.State != license.StateValid && ev.State != license.StateGrace {
		return false
	}
	if ev.Payload == nil {
		return false
	}
	return ev.Payload.HasFeature(f)
}
