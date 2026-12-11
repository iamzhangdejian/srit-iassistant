package license

import "context"

// limitsCtxKey 是「随请求传递的数量上限」的上下文键。
//
// 用私有空结构体做键，避免与其它包的 context 值撞车。
type limitsCtxKey struct{}

// WithLimits 把授权码里的数量上限挂到请求上下文上。
//
// 为什么不在业务层直接读授权服务：知识库、模型这些高层 service 不持有
// licenser.Service——那是启动期装配的东西，让它们各自去取会把组件耦合
// 到授权实现上。授权闸门本来就在调用链上，顺手把上限塞进 context 是
// 最小侵入的做法。
//
// 未启用授权时上下文里没有这个值，业务层按「不限」处理，行为与改造前
// 完全一致。
func WithLimits(ctx context.Context, lim Limits) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, limitsCtxKey{}, lim)
}

// LimitsFromContext 取出随请求下发的数量上限。
//
// 第二个返回值为 false 表示这次请求没有授权约束（未启用授权，或请求
// 没经过闸门），调用方应当按「不限」处理而不是按 0 处理。
func LimitsFromContext(ctx context.Context) (Limits, bool) {
	if ctx == nil {
		return Limits{}, false
	}
	lim, ok := ctx.Value(limitsCtxKey{}).(Limits)
	return lim, ok
}
