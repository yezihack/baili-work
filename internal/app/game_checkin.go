package app

import (
	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/checkin"
	"github.com/yezihack/baili-work/internal/game"
)

// gameCheckinSink 把独立打卡事件翻译成修行账本流水。
type gameCheckinSink struct {
	game *game.Service
	log  zerolog.Logger
}

// NewGameCheckinSink 构造打卡 → 修行的记账适配器。
func NewGameCheckinSink(gameSvc *game.Service, log zerolog.Logger) checkin.AwardSink {
	return &gameCheckinSink{game: gameSvc, log: log}
}

func (s *gameCheckinSink) Preview(streak int) (int64, int64) {
	if s.game == nil {
		return 0, 0
	}
	return game.CheckinAward(streak)
}

func (s *gameCheckinSink) Credit(ctx checkin.AwardContext) (checkin.Credit, error) {
	if s.game == nil {
		return checkin.Credit{}, nil
	}
	credit, err := s.game.CreditCheckin(game.CheckinCreditInput{
		RecordID: ctx.RecordID,
		GoalID:   ctx.GoalID,
		Streak:   ctx.Streak,
		Day:      ctx.Day,
		At:       ctx.At,
		Stages:   ctx.Stages,
	})
	if err != nil {
		s.log.Warn().Err(err).Int64("goalID", ctx.GoalID).Str("day", ctx.Day).Msg("打卡记账失败")
		return checkin.Credit{}, err
	}
	return checkin.Credit{
		Stone:               credit.Stone,
		Cultivation:         credit.Cultivation,
		StoneLedgerID:       credit.StoneLedgerID,
		CultivationLedgerID: credit.CultivationLedgerID,
	}, nil
}

func (s *gameCheckinSink) Reverse(record checkin.Record, at int64) error {
	if s.game == nil {
		return nil
	}
	err := s.game.ReverseCheckin(record.GoalID, record.Day, record.Stone, record.Cultivation,
		record.StoneLedgerID, record.CultivationLedgerID, at)
	if err != nil {
		s.log.Warn().Err(err).Int64("recordID", record.ID).Str("day", record.Day).Msg("打卡冲正失败")
	}
	return err
}
