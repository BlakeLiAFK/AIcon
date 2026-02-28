import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  // 从历史页复用的 prompt
  const reusePrompt = ref('')

  function setReusePrompt(prompt: string) {
    reusePrompt.value = prompt
  }

  function consumeReusePrompt(): string {
    const p = reusePrompt.value
    reusePrompt.value = ''
    return p
  }

  return {
    reusePrompt,
    setReusePrompt,
    consumeReusePrompt,
  }
})
