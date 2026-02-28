<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import {
  NButton, NInput, NSpace, NTag, NScrollbar,
  NSelect, NSlider, NCollapse, NCollapseItem, NDivider
} from 'naive-ui'
import type { useGenerateConfig } from '../../composables/useGenerateConfig'

// 接收 config composable 的全部返回值
const props = defineProps<{
  config: ReturnType<typeof useGenerateConfig>
  generating: boolean
}>()

const emit = defineEmits<{
  generate: []
}>()

const { t } = useI18n()
</script>

<template>
  <div class="config-panel">
    <!-- 供应商选择 -->
    <NSelect
      :value="config.activeProvider.value"
      :options="config.providerOptions"
      size="small"
      style="margin-bottom: 12px;"
      @update:value="config.handleProviderChange"
    />

    <!-- 模式切换 -->
    <NSpace size="small" style="margin-bottom: 12px;">
      <NButton
        :type="config.mode.value === 'preset' ? 'primary' : 'default'"
        size="small" @click="config.mode.value = 'preset'"
      >{{ t('generate.usePreset') }}</NButton>
      <NButton
        :type="config.mode.value === 'custom' ? 'primary' : 'default'"
        size="small" @click="config.mode.value = 'custom'"
      >{{ t('generate.customPrompt') }}</NButton>
    </NSpace>

    <!-- 预设模式 -->
    <template v-if="config.mode.value === 'preset'">
      <!-- 主题输入 -->
      <div class="section-label">{{ t('generate.subjectLabel') }}</div>
      <NInput
        v-model:value="config.subject.value"
        :placeholder="t('generate.subjectPlaceholder')"
        size="small" style="margin-bottom: 10px;"
      />

      <!-- 分类标签 -->
      <div class="section-label">{{ t('generate.presetLabel') }}</div>
      <NScrollbar style="margin-bottom: 8px;" x-scrollable>
        <NSpace size="small" :wrap="false" style="padding-bottom: 4px;">
          <NTag
            :type="config.activeCategory.value === 'all' ? 'primary' : 'default'"
            :bordered="false" size="small"
            style="cursor: pointer; white-space: nowrap;"
            @click="config.activeCategory.value = 'all'"
          >{{ t('generate.allCategories') }}</NTag>
          <NTag
            v-for="cat in config.categories.value" :key="cat.key"
            :type="config.activeCategory.value === cat.key ? 'primary' : 'default'"
            :bordered="false" size="small"
            style="cursor: pointer; white-space: nowrap;"
            @click="config.activeCategory.value = cat.key"
          >{{ config.categoryName(cat) }}</NTag>
        </NSpace>
      </NScrollbar>

      <!-- 预设网格 -->
      <NScrollbar style="max-height: 120px; margin-bottom: 10px;">
        <div style="display: flex; flex-wrap: wrap; gap: 5px;">
          <NButton
            v-for="p in config.filteredPresets.value" :key="p.id"
            :type="config.selectedPresetId.value === p.id ? 'primary' : 'default'"
            size="tiny" @click="config.selectedPresetId.value = p.id"
          >{{ config.presetName(p) }}</NButton>
        </div>
      </NScrollbar>

      <!-- 参数调节 -->
      <template v-if="config.selectedPreset.value && config.allParams.value.length > 0">
        <NDivider style="margin: 8px 0;" />
        <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px;">
          <span class="section-label" style="margin-bottom: 0;">{{ t('generate.paramAdjust') }}</span>
          <NButton size="tiny" quaternary @click="config.resetParams()">
            {{ t('generate.paramReset') }}
          </NButton>
        </div>

        <!-- 专属参数 -->
        <template v-if="config.presetParams.value.length > 0">
          <div class="param-group-label">{{ t('generate.paramStyle') }}</div>
          <div v-for="param in config.presetParams.value" :key="param.key" class="param-item">
            <div class="param-header">
              <span class="param-label">{{ config.paramName(param) }}</span>
              <NTag size="tiny" :bordered="false" type="primary" round>
                {{ config.optionLabel(param.options[config.paramValues.value[param.key] ?? param.default]) }}
              </NTag>
            </div>
            <template v-if="param.type === 'slider'">
              <NSlider
                :value="config.paramValues.value[param.key] ?? param.default"
                :min="0" :max="param.options.length - 1" :step="1"
                :format-tooltip="config.sliderFormatTooltip(param)"
                style="margin-top: 4px;"
                @update:value="(v: number) => config.paramValues.value[param.key] = v"
              />
            </template>
            <template v-else>
              <div class="select-options">
                <NButton v-for="(opt, oi) in param.options" :key="oi"
                  :type="(config.paramValues.value[param.key] ?? param.default) === oi ? 'primary' : 'default'"
                  size="tiny" @click="config.paramValues.value[param.key] = oi"
                >{{ config.optionLabel(opt) }}</NButton>
              </div>
            </template>
          </div>
        </template>

        <!-- 全局参数 -->
        <template v-if="config.globalParams.value.length > 0">
          <div class="param-group-label" :style="config.presetParams.value.length > 0 ? 'margin-top: 12px;' : ''">
            {{ t('generate.paramGlobal') }}
          </div>
          <div v-for="param in config.globalParams.value" :key="param.key" class="param-item">
            <div class="param-header">
              <span class="param-label">{{ config.paramName(param) }}</span>
              <NTag size="tiny" :bordered="false" type="info" round>
                {{ config.optionLabel(param.options[config.paramValues.value[param.key] ?? param.default]) }}
              </NTag>
            </div>
            <NSlider
              :value="config.paramValues.value[param.key] ?? param.default"
              :min="0" :max="param.options.length - 1" :step="1"
              :format-tooltip="config.sliderFormatTooltip(param)"
              style="margin-top: 4px;"
              @update:value="(v: number) => config.paramValues.value[param.key] = v"
            />
          </div>
        </template>
      </template>

      <!-- 查看 Prompt -->
      <div v-if="config.finalPrompt.value" style="margin-top: 10px;">
        <NCollapse>
          <NCollapseItem :title="t('generate.viewPrompt')" name="prompt">
            <div style="font-size: 11px; color: #888; line-height: 1.5; white-space: pre-wrap; word-break: break-word;">
              {{ config.finalPrompt.value }}
            </div>
          </NCollapseItem>
        </NCollapse>
      </div>
    </template>

    <!-- 自定义模式 -->
    <template v-else>
      <div class="section-label">{{ t('generate.promptLabel') }}</div>
      <NInput
        v-model:value="config.customPrompt.value"
        type="textarea" :placeholder="t('generate.promptPlaceholder')"
        :rows="8" size="small"
      />
    </template>

    <!-- 生成按钮 -->
    <NButton
      type="primary" size="large" block
      style="margin-top: 14px;"
      @click="emit('generate')"
    >{{ t('generate.generateBtn') }}</NButton>
  </div>
</template>

<style scoped>
.config-panel {
  height: 100%;
  display: flex;
  flex-direction: column;
}
.section-label {
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 6px;
}
.param-group-label {
  font-size: 11px;
  color: #999;
  margin-bottom: 6px;
  font-weight: 500;
}
.param-item {
  padding: 8px 10px;
  border-radius: 6px;
  background: rgba(128, 128, 128, 0.04);
  margin-bottom: 6px;
  transition: background 0.2s;
}
.param-item:hover {
  background: rgba(128, 128, 128, 0.08);
}
.param-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 2px;
}
.param-label {
  font-size: 12px;
  font-weight: 600;
}
.select-options {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 6px;
}
</style>
