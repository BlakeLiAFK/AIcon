<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  NModal, NCard, NCheckboxGroup, NCheckbox, NSpace,
  NButton, NInput, NTag, useMessage
} from 'naive-ui'
import { ExportService } from '@wails/aicon/service'
import type { PlatformInfo, AssetSpecInfo } from '@wails/aicon/service'

const props = defineProps<{
  show: boolean
  historyId: number
  assetType?: string    // 'icon' | 'banner' | 'screenshot'
  targetSpec?: string   // banner/screenshot 的规格 key
}>()
const emit = defineEmits<{
  'update:show': [value: boolean]
}>()

const { t, locale } = useI18n()
const message = useMessage()

const platforms = ref<PlatformInfo[]>([])
const assetSpecs = ref<AssetSpecInfo[]>([])
const selectedPlatforms = ref<string[]>(['ios', 'android', 'macos', 'windows'])
const outputPath = ref('~/Desktop')
const exporting = ref(false)

// 是否为素材类型（非图标）
const isAsset = computed(() => props.assetType && props.assetType !== 'icon')

// 当前选中的规格信息
const currentSpec = computed(() => {
  if (!props.targetSpec) return null
  return assetSpecs.value.find(s => s.key === props.targetSpec) || null
})

const specLabel = computed(() => {
  if (!currentSpec.value) return props.targetSpec || ''
  const s = currentSpec.value
  const name = locale.value === 'zh-CN' ? s.nameZh : s.nameEn
  return `${name} (${s.width}×${s.height})`
})

onMounted(async () => {
  try {
    const [pl, specs] = await Promise.all([
      ExportService.GetPlatforms(),
      ExportService.GetAssetSpecs(),
    ])
    platforms.value = pl || []
    assetSpecs.value = specs || []
  } catch (e) {
    console.error('load export data:', e)
  }
})

// 图标导出（ZIP）
async function handleIconExport() {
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

// 素材导出（单 PNG）
async function handleAssetExport() {
  if (!props.targetSpec) {
    message.warning(t('generate.selectSpec'))
    return
  }
  if (!outputPath.value) {
    message.warning(t('message.selectOutputDir'))
    return
  }
  if (!props.historyId) return

  exporting.value = true
  try {
    const result = await ExportService.ExportAsset(
      props.historyId, props.targetSpec, outputPath.value)
    if (result) {
      message.success(t('export.assetSuccess', { path: result.zipPath }))
    }
    emit('update:show', false)
  } catch (e: any) {
    message.error(t('message.exportFailed', { error: e?.message || String(e) }))
  } finally {
    exporting.value = false
  }
}

function handleExport() {
  if (isAsset.value) {
    handleAssetExport()
  } else {
    handleIconExport()
  }
}

const platformName = (p: PlatformInfo) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
</script>

<template>
  <NModal
    :show="show"
    @update:show="emit('update:show', $event)"
    preset="card"
    :title="isAsset ? t('export.assetTitle') : t('export.title')"
    style="width: 500px;"
    :bordered="false"
    :closable="true"
  >
    <!-- 素材导出（Banner / Screenshot） -->
    <template v-if="isAsset">
      <div style="margin-bottom: 12px;">
        <div style="font-size: 12px; color: #888; margin-bottom: 6px;">{{ t('export.targetSpec') }}</div>
        <NTag type="info" :bordered="false">{{ specLabel }}</NTag>
      </div>
      <div style="font-size: 12px; color: #888; margin-bottom: 12px;">
        {{ t('export.assetHint') }}
      </div>
    </template>

    <!-- 图标导出（平台选择） -->
    <template v-else>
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
    </template>

    <div style="margin: 16px 0 8px; font-weight: 600;">{{ t('export.outputDir') }}</div>
    <NInput v-model:value="outputPath" placeholder="~/Desktop" />

    <NSpace justify="end" style="margin-top: 20px;">
      <NButton @click="emit('update:show', false)">{{ t('export.cancel') }}</NButton>
      <NButton type="primary" :loading="exporting" @click="handleExport">
        {{ exporting ? t('export.exporting') : (isAsset ? t('export.exportAssetBtn') : t('export.exportBtn')) }}
      </NButton>
    </NSpace>
  </NModal>
</template>
