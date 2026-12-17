import DefaultTheme from 'vitepress/theme'
import type { Theme } from 'vitepress'
import { onMounted, watch, nextTick } from 'vue'
import { useRoute } from 'vitepress'
import './custom.css'

/**
 * 轻量原生 <dialog> 图片放大预览：点击任意功能截图即可全屏查看细节，
 * 零外部依赖，Esc 或点击空白处即关。
 */
function setupImageLightbox() {
  if (typeof window === 'undefined') return

  let dialog = document.getElementById('wb-img-lightbox') as HTMLDialogElement | null
  if (!dialog) {
    dialog = document.createElement('dialog')
    dialog.id = 'wb-img-lightbox'
    dialog.className = 'wb-lightbox'
    dialog.innerHTML = `
      <div class="wb-lightbox__inner">
        <div class="wb-lightbox__slot"></div>
        <p class="wb-lightbox__caption"></p>
      </div>
    `
    dialog.addEventListener('click', (e) => {
      if (e.target === dialog || (e.target as HTMLElement).classList.contains('wb-lightbox__inner')) {
        dialog?.close()
      }
    })
    document.body.appendChild(dialog)
  }

  const bind = () => {
    const imgs = document.querySelectorAll<HTMLImageElement>('.vp-doc img')
    imgs.forEach((img) => {
      if (img.dataset.lightboxBound === '1') return
      img.dataset.lightboxBound = '1'
      img.classList.add('wb-zoomable')
      img.title = img.title || '点击放大查看高清截图'
      img.addEventListener('click', () => {
        if (!dialog) return
        const slot = dialog.querySelector<HTMLElement>('.wb-lightbox__slot')
        const caption = dialog.querySelector<HTMLElement>('.wb-lightbox__caption')
        if (slot) {
          let targetImg = slot.querySelector<HTMLImageElement>('.wb-lightbox__img')
          if (!targetImg) {
            targetImg = document.createElement('img')
            targetImg.className = 'wb-lightbox__img'
            slot.appendChild(targetImg)
          }
          targetImg.src = img.currentSrc || img.src
          targetImg.alt = img.alt || ''
        }
        if (caption) {
          caption.textContent = img.alt || ''
          caption.style.display = img.alt ? 'block' : 'none'
        }
        if (!dialog.open) dialog.showModal()
      })
    })
  }

  bind()
}

export default {
  extends: DefaultTheme,
  setup() {
    const route = useRoute()
    onMounted(() => {
      nextTick(setupImageLightbox)
    })
    watch(
      () => route.path,
      () => nextTick(setupImageLightbox),
    )
  },
} satisfies Theme
