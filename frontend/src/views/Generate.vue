<script setup lang="ts">
import { onMounted, onUnmounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useGenerateStore } from '../stores/generate'
import { useGenerateConfig } from '../composables/useGenerateConfig'
import { NScrollbar, NEmpty, useMessage } from 'naive-ui'
import ExportDialog from '../components/ExportDialog.vue'
import TimelineCard from '../components/generate/TimelineCard.vue'
import ConfigPanel from '../components/generate/ConfigPanel.vue'
import { GenerateService } from '@wails/aicon/service'
import { Events } from '@wailsio/runtime'
import { ref } from 'vue'

const { t } = useI18n()
const appStore = useAppStore()
const genStore = useGenerateStore()
const config = useGenerateConfig()
const message = useMessage()

// 导出弹窗
const showExport = ref(false)
const exportHistoryId = ref(0)

// 时间线任务列表（倒序）
const taskList = computed(() => genStore.sortedTasks())

// 初始化
onMounted(async () => {
  await config.loadConfig()

  // 检查是否有从历史页复用的 prompt
  const reuse = appStore.consumeReusePrompt()
  if (reuse) {
    config.mode.value = 'custom'
    config.customPrompt.value = reuse
  }

  // 监听推理文本流式事件（唯一需要事件的路径，因为是流式推送）
  Events.On('generate:thinking', (event: any) => {
    const args = event?.data || []
    const taskID = args[0] ?? ''
    const text = args[1] ?? ''
    if (taskID && text) genStore.appendThinking(taskID, text)
  })
})

onUnmounted(() => {
  Events.Off('generate:thinking')
})

// 提交生成（并发，不阻塞按钮）
function handleGenerate() {
  const prompt = config.finalPrompt.value.trim()
  if (!prompt) {
    message.warning(config.mode.value === 'preset'
      ? t('generate.subjectPlaceholder')
      : t('generate.promptPlaceholder'))
    return
  }

  const taskID = crypto.randomUUID()
  genStore.createTask(taskID, prompt)

  // 异步调用，不 await
  GenerateService.Generate(taskID, prompt).then((result: any) => {
    if (result) {
      genStore.completeTask(taskID, result.imageBase64, result.historyId, result.thinkingText, result.latencyMs)
    }
  }).catch((e: any) => {
    const errMsg = e?.message || String(e)
    genStore.failTask(taskID, errMsg)
    message.error(errMsg)
  })
}

// 从时间线卡片触发重试
function handleRetry(prompt: string) {
  config.mode.value = 'custom'
  config.customPrompt.value = prompt
  handleGenerate()
}

// 导出
function handleExport(historyId: number) {
  exportHistoryId.value = historyId
  showExport.value = true
}

// 移除卡片
function handleRemove(taskId: string) {
  genStore.removeTask(taskId)
}
</script>

<template>
  <div class="generate-layout">
    <!-- 左侧：时间线 -->
    <div class="timeline-column">
      <NScrollbar style="height: 100%;">
        <div class="timeline-content">
          <template v-if="taskList.length > 0">
            <TimelineCard
              v-for="task in taskList" :key="task.id"
              :task="task"
              @export="handleExport"
              @retry="handleRetry"
              @remove="handleRemove"
            />
          </template>
          <NEmpty v-else :description="t('timeline.empty')" style="padding: 60px 0;" />
        </div>
      </NScrollbar>
    </div>

    <!-- 右侧：配置面板 -->
    <div class="config-column">
      <NScrollbar style="height: 100%;">
        <div class="config-content">
          <ConfigPanel
            :config="config"
            :generating="genStore.hasGenerating()"
            @generate="handleGenerate"
          />
        </div>
      </NScrollbar>
    </div>

    <ExportDialog v-model:show="showExport" :history-id="exportHistoryId" />
  </div>
</template>

<style scoped>
.generate-layout {
  display: flex;
  gap: 16px;
  height: calc(100vh - 98px);
  min-height: 400px;
}
.timeline-column {
  flex: 1;
  min-width: 0;
}
.timeline-content {
  padding: 4px 8px 4px 4px;
}
.config-column {
  width: 300px;
  flex-shrink: 0;
}
.config-content {
  padding: 4px 4px 4px 8px;
}
</style>
