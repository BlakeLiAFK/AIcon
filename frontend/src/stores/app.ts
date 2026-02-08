import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  // 当前生成的图片 base64
  const currentImage = ref('')
  // 当前历史 ID
  const currentHistoryId = ref(0)
  // 是否正在生成
  const generating = ref(false)
  // 当前 prompt
  const currentPrompt = ref('')
  // 推理文本（实时流式更新）
  const thinkingText = ref('')
  // 生成耗时 (ms)
  const latencyMs = ref(0)
  // 生成错误信息
  const generateError = ref('')

  function setImage(base64: string, historyId: number) {
    currentImage.value = base64
    currentHistoryId.value = historyId
  }

  function clearImage() {
    currentImage.value = ''
    currentHistoryId.value = 0
  }

  function resetGeneration() {
    thinkingText.value = ''
    latencyMs.value = 0
    generateError.value = ''
  }

  return {
    currentImage,
    currentHistoryId,
    generating,
    currentPrompt,
    thinkingText,
    latencyMs,
    generateError,
    setImage,
    clearImage,
    resetGeneration,
  }
})
