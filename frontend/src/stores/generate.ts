import { defineStore } from 'pinia'
import { reactive } from 'vue'
import type { GenerateTask, TaskStatus } from '../types/generate'

export const useGenerateStore = defineStore('generate', () => {
  // 任务列表（Map 管理，按 taskID 索引）
  const tasks = reactive(new Map<string, GenerateTask>())

  // 计时器 ID
  let timerId: ReturnType<typeof setInterval> | null = null

  // 创建新任务
  function createTask(id: string, prompt: string, assetType: string = 'icon', targetSpec: string = ''): GenerateTask {
    const task: GenerateTask = {
      id,
      prompt,
      assetType,
      targetSpec,
      status: 'generating',
      thinkingText: '',
      imageBase64: '',
      historyId: 0,
      latencyMs: 0,
      elapsedSeconds: 0,
      error: '',
      createdAt: Date.now(),
    }
    tasks.set(id, task)
    ensureTimer()
    return task
  }

  // 追加推理文本
  function appendThinking(id: string, text: string) {
    const task = tasks.get(id)
    if (task) task.thinkingText += text
  }

  // 标记完成
  function completeTask(id: string, imageBase64: string, historyId: number, thinkingText: string, latencyMs: number) {
    const task = tasks.get(id)
    if (!task) return
    task.status = 'completed'
    task.imageBase64 = imageBase64
    task.historyId = historyId
    task.latencyMs = latencyMs
    if (!task.thinkingText && thinkingText) task.thinkingText = thinkingText
    maybeStopTimer()
  }

  // 标记失败
  function failTask(id: string, error: string) {
    const task = tasks.get(id)
    if (!task) return
    task.status = 'failed'
    task.error = error
    maybeStopTimer()
  }

  // 删除任务
  function removeTask(id: string) {
    tasks.delete(id)
    maybeStopTimer()
  }

  // 是否有正在生成的任务
  function hasGenerating(): boolean {
    for (const t of tasks.values()) {
      if (t.status === 'generating') return true
    }
    return false
  }

  // 获取按创建时间倒序排列的任务列表
  function sortedTasks(): GenerateTask[] {
    return Array.from(tasks.values()).sort((a, b) => b.createdAt - a.createdAt)
  }

  // 启动全局计时器（每秒更新所有生成中任务的 elapsedSeconds）
  function ensureTimer() {
    if (timerId) return
    timerId = setInterval(() => {
      let anyGenerating = false
      for (const t of tasks.values()) {
        if (t.status === 'generating') {
          t.elapsedSeconds++
          anyGenerating = true
        }
      }
      if (!anyGenerating) stopTimer()
    }, 1000)
  }

  function stopTimer() {
    if (timerId) { clearInterval(timerId); timerId = null }
  }

  function maybeStopTimer() {
    if (!hasGenerating()) stopTimer()
  }

  function dispose() {
    stopTimer()
  }

  return {
    tasks,
    createTask,
    appendThinking,
    completeTask,
    failTask,
    removeTask,
    hasGenerating,
    sortedTasks,
    dispose,
  }
})
