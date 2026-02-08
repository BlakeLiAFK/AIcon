<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  NModal, NCard, NCheckboxGroup, NCheckbox, NSpace,
  NButton, NInput, useMessage
} from 'naive-ui'
import { ExportService } from '@wails/aicon/service'
import type { PlatformInfo } from '@wails/aicon/service'

const props = defineProps<{
  show: boolean
  historyId: number
}>()
const emit = defineEmits<{
  'update:show': [value: boolean]
}>()

const { t, locale } = useI18n()
const message = useMessage()

const platforms = ref<PlatformInfo[]>([])
const selectedPlatforms = ref<string[]>(['ios', 'android', 'macos', 'windows'])
const outputPath = ref('~/Desktop')
const exporting = ref(false)

onMounted(async () => {
  try {
    platforms.value = await ExportService.GetPlatforms()
  } catch (e) {
    console.error('load platforms:', e)
  }
})

async function handleExport() {
  if (selectedPlatforms.value.length === 0) {
    message.warning(t('message.selectPlatform'))
    return
  }
  if (!outputPath.value) {
    message.warning(t('message.selectOutputDir'))
    return
  }
  if (!props.historyId) return

  exporting.value = true
  try {
    const result = await ExportService.Export(
      props.historyId, selectedPlatforms.value, outputPath.value)
    if (result) {
      message.success(t('export.success', { count: result.fileCount, path: result.zipPath }))
    }
    emit('update:show', false)
  } catch (e: any) {
    message.error(t('message.exportFailed', { error: e?.message || String(e) }))
  } finally {
    exporting.value = false
  }
}

const platformName = (p: PlatformInfo) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
</script>

<template>
  <NModal
    :show="show"
    @update:show="emit('update:show', $event)"
    preset="card"
    :title="t('export.title')"
    style="width: 500px;"
    :bordered="false"
    :closable="true"
  >
    <div style="margin-bottom: 16px; font-weight: 600;">{{ t('export.selectPlatform') }}</div>
    <NCheckboxGroup v-model:value="selectedPlatforms">
      <NSpace vertical>
        <NCheckbox
          v-for="p in platforms"
          :key="p.key"
          :value="p.key"
        >
          {{ platformName(p) }} ({{ t('export.sizes', { count: p.count }) }})
        </NCheckbox>
      </NSpace>
    </NCheckboxGroup>

    <div style="margin: 16px 0 8px; font-weight: 600;">{{ t('export.outputDir') }}</div>
    <NInput v-model:value="outputPath" placeholder="~/Desktop" />

    <NSpace justify="end" style="margin-top: 20px;">
      <NButton @click="emit('update:show', false)">{{ t('export.cancel') }}</NButton>
      <NButton type="primary" :loading="exporting" @click="handleExport">
        {{ exporting ? t('export.exporting') : t('export.exportBtn') }}
      </NButton>
    </NSpace>
  </NModal>
</template>
