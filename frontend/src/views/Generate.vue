<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import {
  NCard, NSpace, NButton, NInput, NGrid, NGridItem,
  NSpin, NImage, NEmpty, NTag, NScrollbar, NSelect,
  useMessage, NDivider, NAlert, NCollapse, NCollapseItem
} from 'naive-ui'
import ExportDialog from '../components/ExportDialog.vue'
import { PresetService, GenerateService, ConfigService } from '@wails/aicon/service'
import type { Preset } from '@wails/aicon/internal/database'
import type { Category } from '@wails/aicon/internal/preset'
import { Events } from '@wailsio/runtime'

const { t, locale } = useI18n()
const store = useAppStore()
const message = useMessage()

// 模式: preset / custom
const mode = ref<'preset' | 'custom'>('preset')
const subject = ref('')
const customPrompt = ref('')
const selectedPresetId = ref<number | null>(null)
const activeCategory = ref('all')
const showExport = ref(false)
const activeProvider = ref('google')

const presets = ref<Preset[]>([])
const categories = ref<Category[]>([])

// 计时器
const elapsedSeconds = ref(0)
let timerInterval: ReturnType<typeof setInterval> | null = null

// 推理文本滚动引用
const thinkingRef = ref<HTMLElement | null>(null)

const providerOptions = [
  { label: 'Google Gemini', value: 'google' },
  { label: 'OpenRouter', value: 'openrouter' },
  { label: 'Custom', value: 'custom' },
]

onMounted(async () => {
  try {
    const [p, c, cfg] = await Promise.all([
      PresetService.GetAll(),
      PresetService.GetCategories(),
      ConfigService.GetAll(),
    ])
    presets.value = p || []
    categories.value = c || []
    if (cfg.provider) activeProvider.value = cfg.provider
  } catch (e) {
    console.error('load presets:', e)
  }

  // 监听后端推理事件
  Events.On('generate:thinking', (event: any) => {
    const text = event?.data?.[0] ?? event?.data ?? ''
    if (text) {
      store.thinkingText += text
      nextTick(() => {
        if (thinkingRef.value) {
          thinkingRef.value.scrollTop = thinkingRef.value.scrollHeight
        }
      })
    }
  })

  Events.On('generate:error', (event: any) => {
    const errMsg = event?.data?.[0] ?? event?.data ?? ''
    if (errMsg) {
      store.generateError = String(errMsg)
    }
  })
})

onUnmounted(() => {
  Events.Off('generate:thinking')
  Events.Off('generate:error')
  stopTimer()
})

function startTimer() {
  elapsedSeconds.value = 0
  timerInterval = setInterval(() => {
    elapsedSeconds.value++
  }, 1000)
}

function stopTimer() {
  if (timerInterval) {
    clearInterval(timerInterval)
    timerInterval = null
  }
}

const filteredPresets = computed(() => {
  if (activeCategory.value === 'all') return presets.value
  return presets.value.filter(p => p.category === activeCategory.value)
})

const selectedPreset = computed(() => {
  if (!selectedPresetId.value) return null
  return presets.value.find(p => p.id === selectedPresetId.value) || null
})

const presetName = (p: Preset) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
const categoryName = (c: Category) => locale.value === 'zh-CN' ? c.nameZh : c.nameEn

// 构造最终 prompt
const finalPrompt = computed(() => {
  if (mode.value === 'custom') return customPrompt.value
  if (!selectedPreset.value || !subject.value) return ''
  return selectedPreset.value.promptTmpl.replace('{subject}', subject.value)
})

async function handleProviderChange(val: string) {
  activeProvider.value = val
  try {
    await ConfigService.Set('provider', val)
  } catch (e) {
    console.error(e)
  }
}

async function handleGenerate() {
  if (!finalPrompt.value.trim()) {
    message.warning(mode.value === 'preset'
      ? t('generate.subjectPlaceholder')
      : t('generate.promptPlaceholder'))
    return
  }
  store.generating = true
  store.resetGeneration()
  store.currentPrompt = finalPrompt.value
  startTimer()

  try {
    const result = await GenerateService.Generate(finalPrompt.value)
    if (result) {
      store.setImage(result.imageBase64, result.historyId)
      store.latencyMs = result.latencyMs
      // 如果事件没推送到推理文本，用返回值补充
      if (!store.thinkingText && result.thinkingText) {
        store.thinkingText = result.thinkingText
      }
      message.success(t('message.success'))
    }
  } catch (e: any) {
    const errMsg = e?.message || String(e)
    store.generateError = errMsg
    message.error(errMsg)
  } finally {
    store.generating = false
    stopTimer()
  }
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}
</script>

<template>
  <div style="max-width: 960px; margin: 0 auto;">
    <!-- 顶部操作栏 -->
    <NSpace style="margin-bottom: 16px;" align="center" justify="space-between">
      <NSpace>
        <NButton
          :type="mode === 'preset' ? 'primary' : 'default'"
          size="small"
          @click="mode = 'preset'"
        >{{ t('generate.usePreset') }}</NButton>
        <NButton
          :type="mode === 'custom' ? 'primary' : 'default'"
          size="small"
          @click="mode = 'custom'"
        >{{ t('generate.customPrompt') }}</NButton>
      </NSpace>
      <NSelect
        :value="activeProvider"
        :options="providerOptions"
        size="small"
        style="width: 180px;"
        @update:value="handleProviderChange"
      />
    </NSpace>

    <NGrid :x-gap="16" :y-gap="16" :cols="2">
      <!-- 左侧: 输入区 -->
      <NGridItem>
        <NCard size="small" style="min-height: 420px;">
          <!-- 预设模式 -->
          <template v-if="mode === 'preset'">
            <div style="margin-bottom: 12px; font-weight: 600;">{{ t('generate.subjectLabel') }}</div>
            <NInput
              v-model:value="subject"
              :placeholder="t('generate.subjectPlaceholder')"
              size="large"
              style="margin-bottom: 16px;"
            />

            <div style="margin-bottom: 8px; font-weight: 600;">{{ t('generate.presetLabel') }}</div>

            <!-- 分类标签 -->
            <NSpace style="margin-bottom: 12px;" size="small" :wrap="true">
              <NTag
                :type="activeCategory === 'all' ? 'primary' : 'default'"
                :bordered="false"
                style="cursor: pointer;"
                @click="activeCategory = 'all'"
              >{{ t('generate.allCategories') }}</NTag>
              <NTag
                v-for="cat in categories"
                :key="cat.key"
                :type="activeCategory === cat.key ? 'primary' : 'default'"
                :bordered="false"
                style="cursor: pointer;"
                @click="activeCategory = cat.key"
              >{{ categoryName(cat) }}</NTag>
            </NSpace>

            <!-- 预设列表 -->
            <NScrollbar style="max-height: 220px;">
              <NSpace vertical size="small">
                <NButton
                  v-for="p in filteredPresets"
                  :key="p.id"
                  :type="selectedPresetId === p.id ? 'primary' : 'default'"
                  size="small"
                  block
                  style="text-align: left; justify-content: flex-start;"
                  @click="selectedPresetId = p.id"
                >
                  {{ presetName(p) }}
                </NButton>
              </NSpace>
            </NScrollbar>
          </template>

          <!-- 自定义模式 -->
          <template v-else>
            <div style="margin-bottom: 12px; font-weight: 600;">{{ t('generate.promptLabel') }}</div>
            <NInput
              v-model:value="customPrompt"
              type="textarea"
              :placeholder="t('generate.promptPlaceholder')"
              :rows="12"
              size="large"
            />
          </template>

          <!-- 预设模式: 查看完整 Prompt -->
          <div v-if="mode === 'preset' && finalPrompt" style="margin-top: 12px;">
            <NCollapse>
              <NCollapseItem :title="t('generate.viewPrompt')" name="prompt">
                <div style="font-size: 12px; color: #666; line-height: 1.6; white-space: pre-wrap; word-break: break-word;">
                  {{ finalPrompt }}
                </div>
              </NCollapseItem>
            </NCollapse>
          </div>

          <NDivider style="margin: 16px 0 12px;" />

          <NButton
            type="primary"
            size="large"
            block
            :loading="store.generating"
            :disabled="store.generating"
            @click="handleGenerate"
          >
            {{ store.generating ? t('generate.generating') : t('generate.generateBtn') }}
          </NButton>
        </NCard>
      </NGridItem>

      <!-- 右侧: 预览区 -->
      <NGridItem>
        <NCard size="small" style="min-height: 420px; display: flex; flex-direction: column;">
          <!-- 错误显示 -->
          <NAlert v-if="store.generateError" type="error" closable style="margin-bottom: 12px;"
            @close="store.generateError = ''">
            <template #header>{{ t('generate.errorOccurred') }}</template>
            <div style="font-size: 12px; word-break: break-all; max-height: 80px; overflow-y: auto;">
              {{ store.generateError }}
            </div>
          </NAlert>

          <!-- 计时器 -->
          <div v-if="store.generating" style="text-align: center; color: #888; font-size: 13px; margin-bottom: 8px;">
            {{ t('generate.elapsed') }}: {{ elapsedSeconds }}{{ t('generate.seconds') }}
          </div>

          <!-- 耗时显示 -->
          <div v-if="!store.generating && store.latencyMs > 0"
            style="text-align: center; color: #888; font-size: 12px; margin-bottom: 8px;">
            {{ t('generate.latency') }}: {{ (store.latencyMs / 1000).toFixed(1) }}{{ t('generate.seconds') }}
          </div>

          <!-- 图片预览 -->
          <NSpin :show="store.generating" style="width: 100%; flex: 1;">
            <div v-if="store.currentImage" style="text-align: center;">
              <NImage
                :src="'data:image/png;base64,' + store.currentImage"
                :width="280"
                style="border-radius: 24px; box-shadow: 0 4px 24px rgba(0,0,0,0.12);"
              />
              <div style="margin-top: 12px;">
                <NSpace justify="center">
                  <NButton size="small" @click="handleGenerate" :disabled="store.generating">
                    {{ t('generate.regenerate') }}
                  </NButton>
                  <NButton size="small" type="primary" @click="showExport = true">
                    {{ t('generate.export') }}
                  </NButton>
                </NSpace>
              </div>
            </div>
            <NEmpty v-else-if="!store.generating" :description="t('generate.noImage')" style="padding: 60px 0;" />
          </NSpin>

          <!-- 推理文本面板 -->
          <div v-if="store.thinkingText || store.generating"
            style="margin-top: 12px; border-top: 1px solid rgba(128,128,128,0.15); padding-top: 8px;">
            <NCollapse :default-expanded-names="['thinking']">
              <NCollapseItem :title="t('generate.thinking')" name="thinking">
                <div ref="thinkingRef"
                  style="max-height: 150px; overflow-y: auto; font-size: 12px; color: #666; line-height: 1.6; white-space: pre-wrap; word-break: break-word;">
                  {{ store.thinkingText || t('generate.thinkingEmpty') }}
                </div>
              </NCollapseItem>
            </NCollapse>
          </div>
        </NCard>
      </NGridItem>
    </NGrid>

    <!-- 导出对话框 -->
    <ExportDialog
      v-model:show="showExport"
      :history-id="store.currentHistoryId"
    />
  </div>
</template>
