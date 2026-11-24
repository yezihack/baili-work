package app

import (
	"github.com/rs/zerolog"

	"workbench/internal/game"
	"workbench/internal/todo"
)

// gameCheckinSink 把 TODO 打卡事件翻译成修行账本流水。
// 与 gameAwardSink 并列：打卡是独立行为，不借用任务完成奖励的「终身一次」口径。
type gameCheckinSink struct {
	game *game.Service
	log  zerolog.Logger
}

// NewGameCheckinSink 构造 TODO 打卡 → 修行的记账适配器。
func NewGameCheckinSink(gameSvc *game.Service, log zerolog.Logger) todo.CheckinAwardSink {
	return &gameCheckinSink{game: gameSvc, log: log}
}

// PreviewCheckin 只算数不写库，供打卡卡片显示「下一次可得」。
func (s *gameCheckinSink) PreviewCheckin(priority, streak int) (int64, int64) {
	if s.game == nil {
		return 0, 0
	}
	return game.CheckinAward(priority, streak)
}

// CreditCheckin 发放一次打卡奖励，返回两条流水的行 ID。
func (s *gameCheckinSink) CreditCheckin(recordID, taskID int64, priority, streak int, day string, at int64) (todo.CheckinCredit, error) {
	if s.game == nil {
		return todo.CheckinCredit{}, nil
	}
	credit, err := s.game.CreditCheckin(recordID, taskID, priority, streak, day, at)
	if err != nil {
		s.log.Warn().Err(err).Int64("taskID", taskID).Str("day", day).Msg("打卡记账失败")
		return todo.CheckinCredit{}, err
	}
	return todo.CheckinCredit{
		Stone:               credit.Stone,
		Cultivation:         credit.Cultivation,
		StoneLedgerID:       credit.StoneLedgerID,
		CultivationLedgerID: credit.CultivationLedgerID,
	}, nil
}

// ReverseCheckin 按原流水行 ID 追加负向冲正；game 层按冲正键去重。
func (s *gameCheckinSink) ReverseCheckin(record todo.CheckinRecord, at int64) error {
	if s.game == nil {
		return nil
	}
	err := s.game.ReverseCheckin(record.TaskID, record.Day, record.Stone, record.Cultivation,
		record.StoneLedgerID, record.CultivationLedgerID, at)
	if err != nil {
		s.log.Warn().Err(err).Int64("recordID", record.ID).Str("day", record.Day).Msg("打卡冲正失败")
	}
	return err
}
