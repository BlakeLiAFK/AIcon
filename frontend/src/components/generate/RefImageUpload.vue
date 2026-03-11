<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { NButton } from 'naive-ui'

const props = defineProps<{
  modelValue: string  // base64 字符串
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const { t } = useI18n()
const isDragging = ref(false)

// 将文件转为 base64
function fileToBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      const result = reader.result as string
      // 去掉 "data:image/xxx;base64," 前缀，只保留 base64 内容
      const comma = result.indexOf(',')
      resolve(comma >= 0 ? result.slice(comma + 1) : result)
    }
    reader.onerror = reject
    reader.readAsDataURL(file)
  })
}

async function handleFile(file: File) {
  if (!file.type.startsWith('image/')) return
  const b64 = await fileToBase64(file)
  emit('update:modelValue', b64)
}

function handleDrop(e: DragEvent) {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) handleFile(file)
}

function handleFileInput(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) handleFile(file)
  input.value = ''
}

function triggerFileInput() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = 'image/*'
  input.onchange = handleFileInput
  input.click()
}
</script>

<template>
  <div
    class="ref-upload-area"
    :class="{ dragging: isDragging, 'has-image': !!modelValue }"
    @dragover.prevent="isDragging = true"
    @dragleave.prevent="isDragging = false"
    @drop.prevent="handleDrop"
    @click="!modelValue && triggerFileInput()"
  >
    <!-- 已有图片：显示预览 + 替换/清除按钮 -->
    <template v-if="modelValue">
      <img
        :src="'data:image/png;base64,' + modelValue"
        class="ref-preview"
        alt="ref"
      />
      <div class="ref-actions">
        <NButton size="tiny" @click.stop="triggerFileInput()">
          {{ t('generate.refChange') }}
        </NButton>
        <NButton size="tiny" quaternary @click.stop="emit('update:modelValue', '')">
          {{ t('generate.refClear') }}
        </NButton>
      </div>
    </template>

    <!-- 空状态：拖拽或点击上传 -->
    <template v-else>
      <div class="upload-hint">
        <span class="upload-icon">+</span>
        <span class="upload-text">{{ t('generate.refUploadHint') }}</span>
      </div>
    </template>
  </div>
</template>

<style scoped>
.ref-upload-area {
  border: 1.5px dashed rgba(128, 128, 128, 0.3);
  border-radius: 8px;
  min-height: 72px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: border-color 0.2s, background 0.2s;
  overflow: hidden;
  position: relative;
}

.ref-upload-area:hover:not(.has-image) {
  border-color: var(--n-color-target, #18a058);
  background: rgba(24, 160, 88, 0.04);
}

.ref-upload-area.dragging {
  border-color: var(--n-color-target, #18a058);
  background: rgba(24, 160, 88, 0.08);
}

.ref-upload-area.has-image {
  cursor: default;
  border-style: solid;
  border-color: rgba(128, 128, 128, 0.2);
  flex-direction: column;
  gap: 6px;
  padding: 8px;
}

.ref-preview {
  max-width: 100%;
  max-height: 80px;
  object-fit: contain;
  border-radius: 4px;
}

.ref-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  justify-content: center;
}

.upload-hint {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.upload-icon {
  font-size: 22px;
  line-height: 1;
  color: rgba(128, 128, 128, 0.5);
}

.upload-text {
  font-size: 11px;
  color: rgba(128, 128, 128, 0.7);
  text-align: center;
  padding: 0 8px;
}
</style>
