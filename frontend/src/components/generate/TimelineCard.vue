<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  NCard, NButton, NSpace, NImage, NTag,
  NCollapse, NCollapseItem, NSpin, NAlert
} from 'naive-ui'
import type { GenerateTask } from '../../types/generate'

const props = defineProps<{
  task: GenerateTask
}>()

const emit = defineEmits<{
  export: [historyId: number, assetType: string, targetSpec: string]
  retry: [prompt: string]
  remove: [taskId: string]
}>()

const { t } = useI18n()

// 根据素材类型决定预览尺寸
const previewSize = computed(() => {
  switch (props.task.assetType) {
    case 'banner':     return { width: 160, height: 80,  radius: '6px' }
    case 'screenshot': return { width: 60,  height: 106, radius: '8px' }
    default:           return { width: 96,  height: 96,  radius: '16px' }
  }
})

const statusColor = computed(() => {
  switch (props.task.status) {
    case 'generating': return 'info'
    case 'completed': return 'success'
    case 'failed': return 'error'
  }
})

const statusText = computed(() => {
  switch (props.task.status) {
    case 'generating': return t('timeline.generating')
    case 'completed': return t('timeline.completed')
    case 'failed': return t('timeline.failed')
  }
})

const timeDisplay = computed(() => {
  if (props.task.status === 'generating') {
    return `${props.task.elapsedSeconds}${t('generate.seconds')}`
  }
  if (props.task.latencyMs > 0) {
    return `${(props.task.latencyMs / 1000).toFixed(1)}${t('generate.seconds')}`
  }
  return ''
})

// 截取 prompt 前 60 个字符做摘要
const promptSummary = computed(() => {
  const p = props.task.prompt
  return p.length > 60 ? p.slice(0, 60) + '...' : p
})
</script>

<template>
  <NCard size="small" class="timeline-card" :class="'status-' + task.status">
    <!-- 头部：状态 + 时间 -->
    <div class="card-header">
      <NTag :type="statusColor" size="small" round :bordered="false">
        {{ statusText }}
      </NTag>
      <span v-if="timeDisplay" class="time-display">{{ timeDisplay }}</span>
    </div>

    <!-- 错误提示 -->
    <NAlert v-if="task.status === 'failed' && task.error" type="error" size="small"
      style="margin: 8px 0; font-size: 12px;">
      {{ task.error }}
    </NAlert>

    <!-- 主体内容 -->
    <div class="card-body">
      <!-- 生成中：加载动画 + prompt 摘要 -->
      <template v-if="task.status === 'generating'">
        <div class="generating-body">
          <NSpin size="small" />
          <span class="prompt-summary">{{ promptSummary }}</span>
        </div>
      </template>

      <!-- 完成：图片预览 -->
      <template v-else-if="task.status === 'completed' && task.imageBase64">
        <div class="completed-body">
          <NImage
            :src="'data:image/png;base64,' + task.imageBase64"
            :width="previewSize.width"
            :height="previewSize.height"
            object-fit="cover"
            :style="`border-radius: ${previewSize.radius}; box-shadow: 0 2px 12px rgba(0,0,0,0.1); flex-shrink: 0;`"
          />
          <div class="completed-info">
            <div class="prompt-summary">{{ promptSummary }}</div>
            <NSpace size="small" style="margin-top: 8px;">
              <NButton size="tiny" type="primary" @click="emit('export', task.historyId, task.assetType, task.targetSpec)">
                {{ t('generate.export') }}
              </NButton>
              <NButton size="tiny" @click="emit('retry', task.prompt)">
                {{ t('generate.regenerate') }}
              </NButton>
              <NButton size="tiny" quaternary @click="emit('remove', task.id)">
                {{ t('timeline.dismiss') }}
              </NButton>
            </NSpace>
          </div>
        </div>
      </template>

      <!-- 失败：重试 -->
      <template v-else-if="task.status === 'failed'">
        <div class="failed-body">
          <span class="prompt-summary">{{ promptSummary }}</span>
          <NSpace size="small" style="margin-top: 8px;">
            <NButton size="tiny" type="primary" @click="emit('retry', task.prompt)">
              {{ t('timeline.retry') }}
            </NButton>
            <NButton size="tiny" quaternary @click="emit('remove', task.id)">
              {{ t('timeline.dismiss') }}
            </NButton>
          </NSpace>
        </div>
      </template>
    </div>

    <!-- 推理文本折叠区 -->
    <div v-if="task.thinkingText" class="thinking-section">
      <NCollapse>
        <NCollapseItem :title="t('generate.thinking')" name="thinking">
          <div class="thinking-text">{{ task.thinkingText }}</div>
        </NCollapseItem>
      </NCollapse>
    </div>
  </NCard>
</template>

<style scoped>
.timeline-card {
  margin-bottom: 10px;
  transition: border-color 0.3s;
}
.timeline-card.status-generating {
  border-left: 3px solid var(--n-color-target, #18a058);
}
.timeline-card.status-completed {
  border-left: 3px solid #18a058;
}
.timeline-card.status-failed {
  border-left: 3px solid #d03050;
}
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}
.time-display {
  font-size: 12px;
  color: #888;
}
.card-body {
  min-height: 40px;
}
.generating-body {
  display: flex;
  align-items: center;
  gap: 10px;
}
.completed-body {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}
.completed-info {
  flex: 1;
  min-width: 0;
}
.failed-body {
  display: flex;
  flex-direction: column;
}
.prompt-summary {
  font-size: 12px;
  color: #666;
  line-height: 1.5;
  word-break: break-word;
}
.thinking-section {
  margin-top: 8px;
  border-top: 1px solid rgba(128, 128, 128, 0.12);
  padding-top: 6px;
}
.thinking-text {
  max-height: 120px;
  overflow-y: auto;
  font-size: 12px;
  color: #666;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
