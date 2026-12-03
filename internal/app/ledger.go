package app

import (
	"context"
	"fmt"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/ai"
	"github.com/yezihack/baili-work/internal/investledger"
)

const ledgerUpdatedEvent = "invest-ledger:updated"

func (a *App) requireLedger() (*investledger.Service, error) {
	if a.ledger == nil {
		return nil, fmt.Errorf("投资管理不可用，请检查工作台库路径是否可写")
	}
	return a.ledger, nil
}

func (a *App) notifyLedgerUpdated() {
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, ledgerUpdatedEvent)
	}
}

// startLedgerAutoRefresh 启动后补一次昨日收益，此后每 6 小时检查一次。
// 单个标的抓取失败只记日志，不阻断其他持仓。
func (a *App) startLedgerAutoRefresh() {
	if _, err := a.requireLedger(); err != nil || a.ledgerStop != nil {
		return
	}
	stop := make(chan struct{})
	a.ledgerStop = stop
	go func() {
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-stop:
			return
		}
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			if _, err := a.refreshLedgerOnce(); err != nil {
				a.log.Warn().Err(err).Msg("投资管理自动刷新失败")
			}
			select {
			case <-ticker.C:
			case <-stop:
				return
			}
		}
	}()
}

func (a *App) refreshLedgerOnce() (investledger.RefreshResult, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.RefreshResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	res, err := ledger.RefreshDaily(ctx)
	if err != nil {
		return res, err
	}
	if res.Updated > 0 {
		a.log.Info().Int("snapshots", res.Updated).Str("latest", res.LatestDate).Msg("投资管理已更新昨日收益")
		a.notifyLedgerUpdated()
	}
	return res, nil
}

// LedgerLookupAsset 根据基金 / 股票代码查询名称与最新净值，供录入表单自动填充。
func (a *App) LedgerLookupAsset(code, assetType string) (investledger.AssetLookup, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.AssetLookup{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return ledger.Lookup(ctx, code, assetType)
}

// LedgerOverview 读取投资管理汇总：持仓列表、总收益、资产分布与近期每日收益。
func (a *App) LedgerOverview() (investledger.Overview, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.Overview{}, err
	}
	return ledger.Overview()
}

// LedgerAddHolding 新增一笔持仓。
func (a *App) LedgerAddHolding(in investledger.HoldingInput) (int64, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return 0, err
	}
	id, err := ledger.Create(in)
	if err != nil {
		return 0, err
	}
	a.notifyLedgerUpdated()
	return id, nil
}

// LedgerUpdateHolding 编辑一笔持仓；余额变化会写入今日快照。
func (a *App) LedgerUpdateHolding(id int64, in investledger.HoldingInput) error {
	ledger, err := a.requireLedger()
	if err != nil {
		return err
	}
	if err := ledger.Update(id, in); err != nil {
		return err
	}
	a.notifyLedgerUpdated()
	return nil
}

// LedgerArchiveHolding 归档持仓（软删除，历史与报告保留）。
func (a *App) LedgerArchiveHolding(id int64) error {
	ledger, err := a.requireLedger()
	if err != nil {
		return err
	}
	if err := ledger.Archive(id); err != nil {
		return err
	}
	a.notifyLedgerUpdated()
	return nil
}

// LedgerAddSnapshot 人工补录某日余额 / 净值。
func (a *App) LedgerAddSnapshot(id int64, in investledger.SnapshotInput) error {
	ledger, err := a.requireLedger()
	if err != nil {
		return err
	}
	if err := ledger.UpsertSnapshot(id, in); err != nil {
		return err
	}
	a.notifyLedgerUpdated()
	return nil
}

// LedgerRefreshDaily 手动刷新各持仓的昨日收益（自动刷新也走同一入口的逻辑）。
func (a *App) LedgerRefreshDaily() (investledger.RefreshResult, error) {
	return a.refreshLedgerOnce()
}

// LedgerHistory 读取某笔持仓的历史快照与结构化分析结果。
func (a *App) LedgerHistory(id int64, limit int) (investledger.HistoryResult, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.HistoryResult{}, err
	}
	return ledger.History(id, limit)
}

// LedgerGenerateReport 生成并保存报告。withAI=true 时调用已配置的模型做深度分析。
func (a *App) LedgerGenerateReport(id int64, withAI bool, focus string) (investledger.Report, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return investledger.Report{}, err
	}
	history, err := ledger.History(id, 0)
	if err != nil {
		return investledger.Report{}, err
	}

	kind := investledger.ReportKindData
	title := fmt.Sprintf("%s（%s）数据分析报告", history.Holding.Name, history.Holding.Code)
	content := investledger.MarkdownReport(history.Holding, history.Snapshots, history.Analysis)

	if withAI {
		// 深度分析需要跨持仓视角：集中度、重复暴露、单笔在持仓中的角色。
		overview, err := ledger.Overview()
		if err != nil {
			return investledger.Report{}, err
		}
		client, err := a.aiClient()
		if err != nil {
			return investledger.Report{}, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), a.aiTimeout())
		defer cancel()
		material := investledger.AnalysisMaterial{
			Holding:    history.Holding,
			Analysis:   history.Analysis,
			Snapshots:  history.Snapshots,
			Focus:      focus,
			Portfolio:  overview.Holdings,
			Totals:     overview.Totals,
			Allocation: overview.Allocation,
		}
		prompt := investledger.AnalysisPrompt(material)
		text, err := client.Chat(ctx, []ai.Message{
			{Role: "system", Content: investledger.AnalysisSystemPrompt},
			{Role: "user", Content: prompt},
		})
		if err != nil {
			return investledger.Report{}, err
		}
		if text == "" {
			return investledger.Report{}, fmt.Errorf("AI 未返回分析内容")
		}
		kind = investledger.ReportKindAI
		title = fmt.Sprintf("%s（%s）AI 深度分析", history.Holding.Name, history.Holding.Code)
		content = text
	}

	report, err := ledger.SaveReport(id, kind, title, content)
	if err != nil {
		return investledger.Report{}, err
	}
	a.notifyLedgerUpdated()
	return report, nil
}

// LedgerListReports 读取某笔持仓的全部报告。
func (a *App) LedgerListReports(id int64) ([]investledger.Report, error) {
	ledger, err := a.requireLedger()
	if err != nil {
		return nil, err
	}
	return ledger.Reports(id)
}

// LedgerDeleteReport 删除一份报告。
func (a *App) LedgerDeleteReport(id int64) error {
	ledger, err := a.requireLedger()
	if err != nil {
		return err
	}
	if err := ledger.DeleteReport(id); err != nil {
		return err
	}
	a.notifyLedgerUpdated()
	return nil
}
