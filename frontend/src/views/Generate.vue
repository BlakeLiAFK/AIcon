<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useGenerateStore } from '../stores/generate'
import { useGenerateConfig } from '../composables/useGenerateConfig'
import { NScrollbar, NEmpty, NButton, useMessage } from 'naive-ui'
import ExportDialog from '../components/ExportDialog.vue'
import TimelineCard from '../components/generate/TimelineCard.vue'
import ConfigPanel from '../components/generate/ConfigPanel.vue'
import { GenerateService } from '@wails/aicon/service'
import { Events } from '@wailsio/runtime'

const { t } = useI18n()
const appStore = useAppStore()
const genStore = useGenerateStore()
const config = useGenerateConfig()
const message = useMessage()

// 导出弹窗
const showExport = ref(false)
const exportHistoryId = ref(0)
const exportAssetType = ref('icon')
const exportTargetSpec = ref('')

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

  // 监听推理文本流式事件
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
  const assetType = config.assetType.value
  const targetSpec = config.actualTargetSpec.value   // 已包含 custom_WxH 格式

  // 非图标类型需要选择规格
  if (assetType !== 'icon' && !targetSpec) {
    message.warning(t('generate.selectSpec'))
    return
  }

  const prompt = config.finalPrompt.value.trim()
  if (!prompt) {
    message.warning(config.mode.value === 'preset'
      ? (assetType === 'icon' ? t('generate.subjectPlaceholder') : t('generate.noPresetSelected'))
      : t('generate.promptPlaceholder'))
    return
  }

  const taskID = crypto.randomUUID()
  genStore.createTask(taskID, prompt, assetType, targetSpec)

  if (assetType === 'icon') {
    // 图标生成
    GenerateService.Generate(taskID, prompt).then((result: any) => {
      if (result) {
        genStore.completeTask(taskID, result.imageBase64, result.historyId, result.thinkingText, result.latencyMs)
      }
    }).catch((e: any) => {
      const errMsg = e?.message || String(e)
      genStore.failTask(taskID, errMsg)
      message.error(errMsg)
    })
  } else {
    // Banner / Screenshot 生成
    const refImage = config.refImageBase64.value
    GenerateService.GenerateAsset(taskID, prompt, assetType, targetSpec, refImage).then((result: any) => {
      if (result) {
        genStore.completeTask(taskID, result.imageBase64, result.historyId, result.thinkingText, result.latencyMs)
      }
    }).catch((e: any) => {
      const errMsg = e?.message || String(e)
      genStore.failTask(taskID, errMsg)
      message.error(errMsg)
    })
  }
}

// 从时间线卡片触发重试
function handleRetry(prompt: string) {
  config.mode.value = 'custom'
  config.customPrompt.value = prompt
  handleGenerate()
}

// 导出：从卡片获取 assetType 和 targetSpec
function handleExport(historyId: number, assetType: string, targetSpec: string) {
  exportHistoryId.value = historyId
  exportAssetType.value = assetType || 'icon'
  exportTargetSpec.value = targetSpec || ''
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
              @export="(id, at, ts) => handleExport(id, at, ts)"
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
      <div class="config-scroll">
        <NScrollbar style="height: 100%;">
          <div class="config-content">
            <ConfigPanel :config="config" />
          </div>
        </NScrollbar>
      </div>
      <div class="config-footer">
        <NButton
          type="primary" size="large" block
          :loading="genStore.hasGenerating()"
          @click="handleGenerate"
        >{{ t('generate.generateBtn') }}</NButton>
      </div>
    </div>

    <ExportDialog
      v-model:show="showExport"
      :history-id="exportHistoryId"
      :asset-type="exportAssetType"
      :target-spec="exportTargetSpec"
    />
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
  width: 380px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}

.config-scroll {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.config-content {
  padding: 4px 4px 8px 8px;
}

.config-footer {
  flex-shrink: 0;
  padding: 8px 4px 4px 8px;
  border-top: 1px solid rgba(128, 128, 128, 0.1);
}
</style>
