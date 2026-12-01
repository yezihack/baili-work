package app

import (
	"context"
	"time"

	"github.com/yezihack/baili-work/internal/poetry"
)

// DashboardPoem 仪表盘诗词卡片的一次加载结果。
//
// 与 Dashboard 的其它模块一致：失败不外抛 error，而是 Available=false +
// Message，让卡片自身降级，不影响仪表盘其余区域。
type DashboardPoem struct {
	Available bool     `json:"available"`
	Message   string   `json:"message"`
	Title     string   `json:"title"`
	Author    string   `json:"author"`
	Dynasty   string   `json:"dynasty"`
	Type      string   `json:"type"`
	Content   []string `json:"content"`
	FetchedAt string   `json:"fetchedAt"`
}

// poetrySource 是诗词抓取的可注入边界，便于测试替身；为 nil 时卡片降级。
type poetrySource interface {
	Random(ctx context.Context) (poetry.Poem, error)
}

// GetDashboardPoem 取一首随机诗词。
//
// 刻意与 GetDashboard 分开：仪表盘每 10 秒轮询一次，诗词若并入聚合接口会
// 随之频繁请求第三方服务。前端只在进入仪表盘与用户点「换一首」时调用本方法。
func (a *App) GetDashboardPoem() DashboardPoem {
	out := DashboardPoem{Content: []string{}}
	if a.poetryClient == nil {
		out.Message = "诗词服务未初始化"
		return out
	}

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	p, err := a.poetryClient.Random(ctx)
	if err != nil {
		out.Message = err.Error()
		a.log.Warn().Err(err).Msg("获取随机诗词失败")
		return out
	}

	out.Available = true
	out.Title = p.Title
	out.Author = p.Author
	out.Dynasty = p.Dynasty
	out.Type = p.Type
	out.Content = p.Content
	out.FetchedAt = time.Now().Format("2006-01-02 15:04:05")
	return out
}
