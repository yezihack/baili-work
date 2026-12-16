package app

import (
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/ainews"
	"github.com/yezihack/baili-work/internal/config"
)

func TestAINewsReturnsClearErrorWhenDisabled(t *testing.T) {
	a := &App{cfg: config.Default(), log: zerolog.Nop()}
	if _, err := a.AINewsListItems(ainews.ListItemsOptions{}); err == nil {
		t.Fatal("服务为 nil 时 AINewsListItems 应返回明确错误")
	}
	if _, err := a.AINewsHotTopics("zh", false); err == nil {
		t.Fatal("服务为 nil 时 AINewsHotTopics 应返回明确错误")
	}
	if _, err := a.AINewsGetStory("id1", "zh", false); err == nil {
		t.Fatal("服务为 nil 时 AINewsGetStory 应返回明确错误")
	}
	if _, err := a.AINewsListDailies(10, "zh", false); err == nil {
		t.Fatal("服务为 nil 时 AINewsListDailies 应返回明确错误")
	}
	if _, err := a.AINewsGetDaily("", "zh", false); err == nil {
		t.Fatal("服务为 nil 时 AINewsGetDaily 应返回明确错误")
	}
	if _, err := a.AINewsListPeriods("weekly", 10, "zh", false); err == nil {
		t.Fatal("服务为 nil 时 AINewsListPeriods 应返回明确错误")
	}
	if _, err := a.AINewsGetPeriod("weekly", "", "zh", false); err == nil {
		t.Fatal("服务为 nil 时 AINewsGetPeriod 应返回明确错误")
	}
	if _, err := a.AINewsGetResets("codex", true, false); err == nil {
		t.Fatal("服务为 nil 时 AINewsGetResets 应返回明确错误")
	}
}
