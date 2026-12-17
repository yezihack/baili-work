<script setup lang="ts">
/**
 * 曲目红心按钮：所有曲目列表共用的「喜欢 / 取消喜欢」控件。
 *
 * 红心状态来自播放器 store 的 likedIDs（启动时从本地库加载一次），点击后
 * 由 store 统一处理乐观更新、本地落库与云端尽力同步。容器上需阻止事件冒泡，
 * 避免点红心时触发所在行的「点击播放」。
 */
import { computed } from 'vue'
import { Star, StarFilled } from '@element-plus/icons-vue'

import { useI18n } from '@/i18n'
import { useMusicPlayerStore } from '@/stores/musicPlayer'
import type { MusicTrack } from '@/types/music'

const props = defineProps<{
  track: MusicTrack
  /** 紧凑尺寸，用于队列等密集列表 */
  compact?: boolean
}>()

const { t } = useI18n()
const player = useMusicPlayerStore()
const liked = computed(() => player.isLiked(props.track.id))

function onClick(event: MouseEvent): void {
  event.stopPropagation()
  event.preventDefault()
  void player.toggleLike(props.track)
}
</script>

<template>
  <button
    class="like-button"
    :class="{ 'is-liked': liked, 'is-compact': compact }"
    type="button"
    :aria-label="
      liked
        ? t('music.like.unlikeTrackAria', { title: track.title })
        : t('music.like.likeTrackAria', { title: track.title })
    "
    :aria-pressed="liked"
    :title="liked ? t('music.like.unlike') : t('music.like.like')"
    @click="onClick"
    @keydown.enter.stop
    @keydown.space.stop
  >
    <el-icon :size="compact ? 14 : 16">
      <StarFilled v-if="liked" />
      <Star v-else />
    </el-icon>
  </button>
</template>

<style scoped>
.like-button {
  display: inline-flex;
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: var(--music-radius-inner);
  background: transparent;
  color: var(--c-muted);
  cursor: pointer;
  transition: color 160ms var(--music-ease), background 160ms var(--music-ease), transform 160ms var(--music-ease);
}
.like-button.is-compact {
  width: 24px;
  height: 24px;
}
.like-button:hover {
  background: var(--c-surface-3);
  color: var(--music-accent);
}
.like-button.is-liked {
  color: var(--music-accent);
}
.like-button:active {
  transform: scale(0.9);
}
.like-button:focus-visible {
  outline: 2px solid var(--music-accent);
  outline-offset: 2px;
}
@media (prefers-reduced-motion: reduce) {
  .like-button {
    transition: none;
  }
}
</style>
