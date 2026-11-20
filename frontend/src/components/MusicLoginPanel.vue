<script setup lang="ts">
/**
 * 音乐凭证登录面板（设置页内的最小入口）。
 *
 * 本 ticket 只覆盖扫码登录与登录状态展示：二维码、倒计时、801/802/803/800
 * 状态提示与过期重新生成。搜索、歌单与播放器由后续 ticket 提供。
 */
import { onMounted, onUnmounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Loading, SuccessFilled, WarningFilled, Refresh } from '@element-plus/icons-vue'

import {
  musicQRStart,
  musicQRCheck,
  musicLoginState,
  musicClearCredential,
} from '@/api/backend'
import {
  MUSIC_REASON,
  MUSIC_QR_STATUS,
  isMusicProblemReason,
  needsMusicLogin,
  type MusicQRSession,
  type MusicCredentialState,
} from '@/types/music'

const state = ref<MusicCredentialState>({
  logged_in: false,
  reason: MUSIC_REASON.LOGGED_OUT,
  message: '',
  nickname: '',
  user_id: '',
})
const loadingState = ref(false)
const dialogVisible = ref(false)
const session = ref<MusicQRSession | null>(null)
const statusText = ref('')
const countdown = ref(0)

let pollTimer: ReturnType<typeof setInterval> | null = null
let tickTimer: ReturnType<typeof setInterval> | null = null

function stopTimers(): void {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  if (tickTimer !== null) {
    clearInterval(tickTimer)
    tickTimer = null
  }
}

function errText(err: unknown): string {
  return err instanceof Error ? err.message : String(err)
}

async function refreshState(): Promise<void> {
  loadingState.value = true
  try {
    state.value = await musicLoginState()
  } catch (err) {
    state.value = {
      logged_in: false,
      reason: MUSIC_REASON.UNAVAILABLE,
      message: '音乐登录状态读取失败：' + errText(err),
      nickname: '',
      user_id: '',
    }
  } finally {
    loadingState.value = false
  }
}

async function startLogin(): Promise<void> {
  stopTimers()
  loadingState.value = true
  try {
    session.value = await musicQRStart()
    dialogVisible.value = true
    statusText.value = session.value.message
    countdown.value = session.value.expires_in
    // 2 秒轮询扫码状态；1 秒递减倒计时，过期后停止轮询并引导重新生成。
    pollTimer = setInterval(() => { void poll() }, 2000)
    tickTimer = setInterval(() => {
      if (countdown.value > 0) countdown.value--
    }, 1000)
  } catch (err) {
    ElMessage.error('发起扫码登录失败：' + errText(err))
  } finally {
    loadingState.value = false
  }
}

async function poll(): Promise<void> {
  if (!session.value) return
  try {
    const progress = await musicQRCheck(session.value.key)
    statusText.value = progress.message
    if (progress.status === MUSIC_QR_STATUS.SUCCESS) {
      stopTimers()
      dialogVisible.value = false
      await refreshState()
      ElMessage.success('音乐模块登录成功')
      return
    }
    if (progress.status === MUSIC_QR_STATUS.EXPIRED) {
      stopTimers()
      statusText.value = '二维码已过期，请重新生成'
    }
  } catch (err) {
    stopTimers()
    statusText.value = '查询扫码状态失败，请重新生成：' + errText(err)
  }
}

async function regenerate(): Promise<void> {
  await startLogin()
}

async function logout(): Promise<void> {
  loadingState.value = true
  try {
    await musicClearCredential()
    await refreshState()
    ElMessage.success('已清除本机音乐凭证')
  } catch (err) {
    ElMessage.error('清除音乐凭证失败：' + errText(err))
  } finally {
    loadingState.value = false
  }
}

onMounted(() => { void refreshState() })
onUnmounted(stopTimers)
</script>

<template>
  <section class="wb-card p-5" aria-label="音乐凭证登录">
    <div class="flex items-start justify-between gap-3">
      <div>
        <h2 class="text-sm font-semibold text-c-strong">音乐凭证</h2>
        <p class="mt-1 text-xs text-c-muted">
          扫码登录后即可在本机安全访问曲库服务；凭证加密存储，与 AI 密钥分键，互不影响。
        </p>
      </div>
      <el-button
        v-if="state.logged_in"
        size="small"
        :loading="loadingState"
        @click="logout"
      >退出登录</el-button>
      <el-button
        v-else
        type="primary"
        size="small"
        :loading="loadingState"
        @click="startLogin"
      >扫码登录</el-button>
    </div>

    <div class="mt-3 flex flex-wrap items-center gap-2 text-xs" role="status" aria-live="polite">
      <el-icon v-if="state.logged_in"><SuccessFilled /></el-icon>
      <el-icon v-else-if="isMusicProblemReason(state.reason)">
        <WarningFilled />
      </el-icon>
      <el-icon v-else><Loading /></el-icon>
      <span class="text-c-strong">
        {{ state.logged_in ? `已登录：${state.nickname || state.user_id}` : state.message }}
      </span>
      <el-button
        v-if="needsMusicLogin(state.reason)"
        link
        type="primary"
        size="small"
        @click="startLogin"
      >重新扫码</el-button>
    </div>

    <el-dialog v-model="dialogVisible" title="音乐模块扫码登录" width="380px" align-center>
      <div class="flex flex-col items-center gap-3">
        <div class="qr-frame">
          <img
            v-if="session?.qr_image"
            :src="session.qr_image"
            alt="音乐模块扫码登录二维码"
            class="h-48 w-48"
          />
        </div>
        <p class="text-xs text-c-strong" role="status" aria-live="polite">{{ statusText }}</p>
        <p class="text-xs text-c-muted">二维码有效期剩余 {{ countdown }} 秒</p>
        <el-button size="small" :icon="Refresh" @click="regenerate">重新生成二维码</el-button>
      </div>
    </el-dialog>
  </section>
</template>

<style scoped>
.qr-frame {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 208px;
  border-radius: 12px;
  background: rgba(127, 127, 127, 0.08);
  padding: 8px;
}
</style>
