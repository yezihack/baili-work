package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/music/liked"
)

// ---------------------------------------------------------------------------
// 曲目红心 /「我喜欢的音乐」绑定结构
//
// 术语见 GLOSSARY.md：本项目的「收藏」专指仓库收藏；音乐侧曲目红心称「喜欢」。
// 本地红心为准，云端同步尽力而为：先写本地库，云端失败不影响本地结果，仅通过
// cloud_synced / cloud_message 告知用户，避免非官方接口失效时本地功能不可用。
// ---------------------------------------------------------------------------

// MusicLikedTrack 本地红心曲目视图。曲目快照来自红心当时的抓拍，不回查曲库。
type MusicLikedTrack struct {
	TrackID   string `json:"track_id"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Album     string `json:"album"`
	CoverURL  string `json:"cover_url"`
	Duration  int    `json:"duration_ms"`
	CreatedAt int64  `json:"created_at"`
}

// MusicLikedListResult 红心列表结果。Reason: ok / empty / unavailable。
type MusicLikedListResult struct {
	Tracks  []MusicLikedTrack `json:"tracks"`
	Reason  string            `json:"reason"`
	Message string            `json:"message"`
}

// MusicLikeStateResult 批量红心状态结果。IDs 是当前已红心的曲目标识集合，
// 供前端一次性初始化页面内所有红心按钮，避免逐首查询。
type MusicLikeStateResult struct {
	IDs     []string `json:"ids"`
	Reason  string   `json:"reason"`
	Message string   `json:"message"`
}

// MusicLikeResult 单次红心动作结果。
// Liked 是本地最终状态；CloudSynced 表示是否已同步到曲库服务账号；
// Reason: ok / logged_out / credential_invalid / unavailable。
type MusicLikeResult struct {
	TrackID      string `json:"track_id"`
	Liked        bool   `json:"liked"`
	CloudSynced  bool   `json:"cloud_synced"`
	Reason       string `json:"reason"`
	Message      string `json:"message"`
	CloudMessage string `json:"cloud_message"`
}

// musicLikedSvc 在本地库不可用时给出统一的可理解文案。
func (a *App) musicLikedSvc() (*liked.Service, string) {
	if a.musicLiked == nil {
		return nil, musicReasonUnavailable
	}
	return a.musicLiked, ""
}

// MusicLikedList 读取本地红心曲目列表，按红心时间倒序。不依赖网络与登录态。
func (a *App) MusicLikedList() MusicLikedListResult {
	svc, reason := a.musicLikedSvc()
	if reason != "" {
		return MusicLikedListResult{
			Tracks: []MusicLikedTrack{}, Reason: reason,
			Message: "本地红心库未就绪，请重启工作台后重试",
		}
	}
	items, err := svc.List()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取本地红心列表失败")
		return MusicLikedListResult{
			Tracks: []MusicLikedTrack{}, Reason: musicReasonUnavailable,
			Message: "读取我喜欢的音乐失败，请稍后重试",
		}
	}
	out := make([]MusicLikedTrack, 0, len(items))
	for _, item := range items {
		out = append(out, MusicLikedTrack{
			TrackID:   item.TrackID,
			Title:     item.Title,
			Artist:    item.Artist,
			Album:     item.Album,
			CoverURL:  item.CoverURL,
			Duration:  item.Duration,
			CreatedAt: item.CreatedAt,
		})
	}
	return MusicLikedListResult{
		Tracks: out, Reason: musicReasonOK,
		Message: fmt.Sprintf("共 %d 首我喜欢的音乐", len(out)),
	}
}

// MusicLikeState 返回全部本地已红心的曲目标识，供前端初始化红心按钮状态。
func (a *App) MusicLikeState() MusicLikeStateResult {
	svc, reason := a.musicLikedSvc()
	if reason != "" {
		return MusicLikeStateResult{IDs: []string{}, Reason: reason, Message: "本地红心库未就绪"}
	}
	items, err := svc.List()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取本地红心状态失败")
		return MusicLikeStateResult{IDs: []string{}, Reason: musicReasonUnavailable, Message: "读取红心状态失败"}
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.TrackID)
	}
	return MusicLikeStateResult{IDs: ids, Reason: musicReasonOK, Message: ""}
}

// MusicLikeSet 红心或取消红心一首曲目。
//
// 流程：先写本地库（必然成功，除非库故障）——like=true 抓拍展示快照落库，
// like=false 删除本地记录；随后「尽力」同步云端：读取凭证、调用红心接口。
// 云端失败时本地状态不回滚，只通过 cloud_synced / cloud_message 告知用户，
// 使非官方接口失效时本地「我喜欢的音乐」仍完全可用（本地为准策略）。
func (a *App) MusicLikeSet(trackID, title, artist, album, coverURL string, durationMS int, like bool) MusicLikeResult {
	trackID = strings.TrimSpace(trackID)
	result := MusicLikeResult{TrackID: trackID, Liked: like}
	if trackID == "" {
		return MusicLikeResult{Reason: musicReasonTrackUnavailable, Message: "曲目标识无效，请重试"}
	}

	// 1) 本地落库为准
	svc, reason := a.musicLikedSvc()
	if reason != "" {
		result.Reason = reason
		result.Message = "本地红心库未就绪，请重启工作台后重试"
		result.Liked = false
		return result
	}
	if like {
		err := svc.Add(liked.Track{
			TrackID: trackID, Title: title, Artist: artist,
			Album: album, CoverURL: coverURL, Duration: durationMS,
		})
		if err != nil {
			a.log.Warn().Err(err).Str("track_id", trackID).Msg("本地红心写入失败")
			result.Reason = musicReasonUnavailable
			result.Message = "保存到「我喜欢的音乐」失败，请稍后重试"
			result.Liked = false
			return result
		}
	} else {
		if err := svc.Remove(trackID); err != nil {
			a.log.Warn().Err(err).Str("track_id", trackID).Msg("本地取消红心失败")
			result.Reason = musicReasonUnavailable
			result.Message = "从「我喜欢的音乐」移除失败，请稍后重试"
			result.Liked = true
			return result
		}
	}

	// 2) 尽力同步云端：未登录 / 接口失效都不改变本地结果
	credential, credReason := a.loadMusicCredentialForBinding()
	if credReason != "" || a.musicCatalog == nil {
		result.Reason = musicReasonOK
		result.Message = likeMessage(like, true)
		result.CloudMessage = "尚未登录曲库服务账号，已保存到本机；登录后会自动同步"
		if a.musicCatalog == nil {
			result.Reason = musicReasonOK
			result.Message = likeMessage(like, true)
			result.CloudMessage = "曲库服务暂不可用，已保存到本机"
		}
		return result
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	if err := a.musicCatalog.SetTrackLike(ctx, credential, trackID, like); err != nil {
		a.log.Warn().Err(err).Str("track_id", trackID).Bool("like", like).Msg("同步云端红心失败")
		result.Reason = musicReasonOK
		result.Message = likeMessage(like, true)
		if errors.Is(err, music.ErrCredentialInvalid) {
			result.CloudMessage = "曲库账号登录已失效，已保存到本机；请重新扫码登录后再同步"
		} else {
			result.CloudMessage = "曲库服务同步失败，已保存到本机，可稍后重试"
		}
		return result
	}

	result.Reason = musicReasonOK
	result.CloudSynced = true
	result.Message = likeMessage(like, true)
	result.CloudMessage = ""
	return result
}

// likeMessage 给出本地操作成功的中文文案。
func likeMessage(like, localOK bool) string {
	if !localOK {
		return "操作失败，请稍后重试"
	}
	if like {
		return "已加入我喜欢的音乐"
	}
	return "已从我喜欢的音乐移除"
}
