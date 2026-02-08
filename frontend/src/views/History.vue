<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '../stores/app'
import {
  NCard, NGrid, NGridItem, NButton, NEmpty, NImage,
  NSpace, NTag, NPagination, NPopconfirm, useMessage,
  NModal, NDescriptions, NDescriptionsItem, NScrollbar
} from 'naive-ui'
import ExportDialog from '../components/ExportDialog.vue'
import { HistoryService } from '@wails/aicon/service'
import type { HistoryItem } from '@wails/aicon/service'

const { t, locale } = useI18n()
const router = useRouter()
const store = useAppStore()
const message = useMessage()

const items = ref<HistoryItem[]>([])
const page = ref(1)
const pageSize = 12
const total = ref(0)
const showExport = ref(false)
const exportHistoryId = ref(0)
const showDetail = ref(false)
const detailItem = ref<HistoryItem | null>(null)

async function loadData() {
  try {
    const [list, count] = await Promise.all([
      HistoryService.GetList(page.value, pageSize),
      HistoryService.GetCount(),
    ])
    items.value = list || []
    total.value = count || 0
  } catch (e) {
    console.error('load history:', e)
  }
}

onMounted(loadData)

async function handleDelete(id: number) {
  try {
    await HistoryService.Delete(id)
    message.success(t('message.success'))
    loadData()
  } catch (e: any) {
    message.error(e?.message || String(e))
  }
}

async function handleReuse(item: HistoryItem) {
  store.currentPrompt = item.prompt
  router.push({ name: 'generate' })
}

async function handleView(item: HistoryItem) {
  try {
    const b64 = await HistoryService.GetImageBase64(item.id)
    store.setImage(b64, item.id)
    router.push({ name: 'generate' })
  } catch (e: any) {
    message.error(e?.message || String(e))
  }
}

function handleExport(id: number) {
  exportHistoryId.value = id
  showExport.value = true
}

function handleDetail(item: HistoryItem) {
  detailItem.value = item
  showDetail.value = true
}

function handlePageChange(p: number) {
  page.value = p
  loadData()
}

function formatFileSize(bytes: number): string {
  if (!bytes) return '-'
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

function formatLatency(ms: number): string {
  if (!ms) return '-'
  return (ms / 1000).toFixed(1) + 's'
}
</script>

<template>
  <div style="max-width: 960px; margin: 0 auto;">
    <h2 style="margin-bottom: 20px;">{{ t('history.title') }}</h2>

    <NEmpty v-if="items.length === 0" :description="t('history.empty')" style="padding: 80px 0;" />

    <NGrid v-else :x-gap="12" :y-gap="12" :cols="4" responsive="screen" :item-responsive="true">
      <NGridItem v-for="item in items" :key="item.id" span="0:4 640:2 1024:1">
        <NCard size="small" hoverable style="cursor: pointer;" @click="handleView(item)">
          <div style="text-align: center; padding: 8px 0;">
            <NImage
              v-if="item.thumbBase64"
              :src="'data:image/png;base64,' + item.thumbBase64"
              :width="120"
              preview-disabled
              style="border-radius: 16px;"
            />
            <div v-else style="width: 120px; height: 120px; background: rgba(128,128,128,0.1); border-radius: 16px; margin: 0 auto;" />
          </div>
          <div style="font-size: 12px; color: #888; margin-top: 8px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
            {{ item.prompt }}
          </div>
          <div style="font-size: 11px; color: #aaa; margin-top: 4px; display: flex; align-items: center; gap: 4px; flex-wrap: wrap;">
            <NTag size="tiny" :bordered="false">{{ item.provider }}</NTag>
            <span v-if="item.latencyMs">{{ formatLatency(item.latencyMs) }}</span>
            <span v-if="item.imageSize">{{ formatFileSize(item.imageSize) }}</span>
            <span style="margin-left: auto;">{{ item.createdAt }}</span>
          </div>
          <NSpace size="small" style="margin-top: 8px;" @click.stop>
            <NButton size="tiny" @click="handleDetail(item)">{{ t('history.detail') }}</NButton>
            <NButton size="tiny" @click="handleReuse(item)">{{ t('history.reuse') }}</NButton>
            <NButton size="tiny" @click="handleExport(item.id)">{{ t('history.export') }}</NButton>
            <NPopconfirm @positive-click="handleDelete(item.id)">
              <template #trigger>
                <NButton size="tiny" type="error">{{ t('history.delete') }}</NButton>
              </template>
              {{ t('history.deleteConfirm') }}
            </NPopconfirm>
          </NSpace>
        </NCard>
      </NGridItem>
    </NGrid>

    <div v-if="total > pageSize" style="margin-top: 20px; text-align: center;">
      <NPagination
        :page="page"
        :page-size="pageSize"
        :item-count="total"
        @update:page="handlePageChange"
      />
    </div>

    <ExportDialog v-model:show="showExport" :history-id="exportHistoryId" />

    <!-- 详情弹窗 -->
    <NModal v-model:show="showDetail" preset="card" :title="t('history.detail')" style="width: 560px;" :bordered="false">
      <template v-if="detailItem">
        <NDescriptions label-placement="left" :column="1" size="small" bordered>
          <NDescriptionsItem label="ID">{{ detailItem.id }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('settings.provider')">{{ detailItem.provider }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('settings.model')">{{ detailItem.model }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('history.latency')">{{ formatLatency(detailItem.latencyMs) }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('history.imageSize')">{{ formatFileSize(detailItem.imageSize) }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('generate.promptLabel')">
            <div style="white-space: pre-wrap; word-break: break-word; max-height: 100px; overflow-y: auto;">
              {{ detailItem.prompt }}
            </div>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('history.thinking')" v-if="detailItem.thinkingText">
            <NScrollbar style="max-height: 200px;">
              <div style="white-space: pre-wrap; word-break: break-word; font-size: 12px; color: #666;">
                {{ detailItem.thinkingText }}
              </div>
            </NScrollbar>
          </NDescriptionsItem>
        </NDescriptions>
        <div style="margin-top: 8px; font-size: 11px; color: #aaa;">
          {{ detailItem.createdAt }}
        </div>
      </template>
    </NModal>
  </div>
</template>
