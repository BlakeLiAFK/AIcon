// 生成任务状态
export type TaskStatus = 'generating' | 'completed' | 'failed'

// 单个生成任务
export interface GenerateTask {
  id: string
  prompt: string
  assetType: string
  targetSpec: string
  status: TaskStatus
  // 推理文本（流式追加）
  thinkingText: string
  // 生成结果
  imageBase64: string
  historyId: number
  // 耗时（毫秒）
  latencyMs: number
  // 前端计时（秒）
  elapsedSeconds: number
  // 错误信息
  error: string
  // 创建时间戳
  createdAt: number
}
