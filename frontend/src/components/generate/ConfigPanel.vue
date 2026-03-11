<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  NButton, NInput, NInputNumber, NSpace, NTag, NScrollbar,
  NSelect, NSlider, NCollapse, NCollapseItem, NDivider, NInputGroup
} from 'naive-ui'
import type { useGenerateConfig } from '../../composables/useGenerateConfig'
import RefImageUpload from './RefImageUpload.vue'
import CategorySidebar from './CategorySidebar.vue'
import PresetCard from './PresetCard.vue'

const props = defineProps<{
  config: ReturnType<typeof useGenerateConfig>
}>()


const { t, locale } = useI18n()

// 目标规格下拉选项（末尾追加自定义分辨率）
const specOptions = computed(() => {
  const list = props.config.filteredAssetSpecs.value.map(s => ({
    label: `${locale.value === 'zh-CN' ? s.nameZh : s.nameEn} (${s.width}×${s.height})`,
    value: s.key,
  }))
  list.push({
    label: locale.value === 'zh-CN' ? '自定义分辨率...' : 'Custom resolution...',
    value: 'custom',
  })
  return list
})

// 素材类型标签配置
const assetTypeTabs = computed(() => [
  { key: 'icon',       label: t('generate.assetIcon') },
  { key: 'banner',     label: t('generate.assetBanner') },
  { key: 'screenshot', label: t('generate.assetScreenshot') },
])

// 各分类的预设数量
const presetCounts = computed(() => {
  const counts: Record<string, number> = {}
  for (const p of props.config.presets.value) {
    counts[p.category] = (counts[p.category] || 0) + 1
  }
  return counts
})

// Banner/Screenshot 模式（分类少，用 NTag wrap）
const isIconMode = computed(() => props.config.assetType.value === 'icon')
</script>

<template>
  <div class="config-panel">
    <!-- 供应商 + 模型选择 -->
    <div class="provider-row">
      <NSelect
        :value="config.activeProvider.value"
        :options="config.providerOptions"
        size="small"
        class="provider-select"
        @update:value="config.handleProviderChange"
      />
      <!-- Google / OpenRouter：下拉模型选择 -->
      <NSelect
        v-if="config.activeProvider.value !== 'custom'"
        :value="config.activeModel.value"
        :options="config.modelOptions.value"
        size="small"
        class="model-select"
        @update:value="config.handleModelChange"
      />
      <!-- Custom：只读显示模型名 -->
      <NInput
        v-else
        :value="config.activeModel.value || '-'"
        :disabled="true"
        size="small"
        class="model-select"
        placeholder="在设置中配置"
      />
    </div>

    <!-- 素材类型切换 -->
    <div class="section-label">{{ t('generate.assetType') }}</div>
    <NSpace size="small" style="margin-bottom: 12px;">
      <NButton
        v-for="tab in assetTypeTabs" :key="tab.key"
        :type="config.assetType.value === tab.key ? 'primary' : 'default'"
        size="small"
        @click="config.assetType.value = tab.key as any"
      >{{ tab.label }}</NButton>
    </NSpace>

    <!-- Banner / Screenshot 专属：目标规格 + 参考图 -->
    <template v-if="config.assetType.value !== 'icon'">
      <div class="section-label">{{ t('generate.targetSpec') }}</div>
      <NSelect
        v-model:value="config.targetSpec.value"
        :options="specOptions"
        :placeholder="t('generate.selectSpec')"
        size="small"
        style="margin-bottom: 8px;"
      />

      <!-- 自定义分辨率输入框 -->
      <div v-if="config.targetSpec.value === 'custom'" class="custom-size-row" style="margin-bottom: 10px;">
        <NInputNumber
          v-model:value="config.customWidth.value"
          :min="64" :max="8192" :step="8"
          size="small" :show-button="false"
          :placeholder="t('generate.customWidth')"
          style="flex: 1;"
        />
        <span style="padding: 0 6px; color: var(--text-color-3); line-height: 28px;">×</span>
        <NInputNumber
          v-model:value="config.customHeight.value"
          :min="64" :max="8192" :step="8"
          size="small" :show-button="false"
          :placeholder="t('generate.customHeight')"
          style="flex: 1;"
        />
        <span style="font-size: 11px; color: var(--text-color-3); line-height: 28px; white-space: nowrap; margin-left: 6px;">px</span>
      </div>

      <div class="section-label">
        {{ t('generate.refImage') }}
        <span class="optional-tag">{{ t('generate.optional') }}</span>
      </div>
      <RefImageUpload
        v-model="config.refImageBase64.value"
        style="margin-bottom: 12px;"
      />
    </template>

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
      <!-- 主题输入（仅图标模式） -->
      <template v-if="config.assetType.value === 'icon'">
        <div class="section-label">{{ t('generate.subjectLabel') }}</div>
        <NInput
          v-model:value="config.subject.value"
          :placeholder="t('generate.subjectPlaceholder')"
          size="small" style="margin-bottom: 10px;"
        />
      </template>

      <!-- 风格预设区域 -->
      <div class="section-label">{{ t('generate.presetLabel') }}</div>

      <!-- Icon 模式：左侧分类侧栏 + 右侧色块网格 -->
      <div v-if="isIconMode" class="preset-area">
        <CategorySidebar
          :categories="config.categories.value"
          :active-category="config.activeCategory.value"
          :preset-counts="presetCounts"
          @update:active-category="config.activeCategory.value = $event"
        />
        <NScrollbar class="preset-grid-wrap">
          <div class="preset-grid">
            <PresetCard
              v-for="p in config.filteredPresets.value" :key="p.id"
              :preset="p"
              :selected="config.selectedPresetId.value === p.id"
              @select="config.selectedPresetId.value = $event"
            />
          </div>
        </NScrollbar>
      </div>

      <!-- Banner/Screenshot 模式：NTag wrap + 色块网格 -->
      <template v-else>
        <NSpace size="small" style="margin-bottom: 8px; flex-wrap: wrap;">
          <NTag
            :type="config.activeCategory.value === 'all' ? 'primary' : 'default'"
            :bordered="false" size="small"
            style="cursor: pointer;"
            @click="config.activeCategory.value = 'all'"
          >{{ locale === 'zh-CN' ? '全部' : 'All' }}</NTag>
          <NTag
            v-for="cat in config.categories.value" :key="cat.key"
            :type="config.activeCategory.value === cat.key ? 'primary' : 'default'"
            :bordered="false" size="small"
            style="cursor: pointer;"
            @click="config.activeCategory.value = cat.key"
          >{{ config.categoryName(cat) }}</NTag>
        </NSpace>
        <div class="preset-grid preset-grid-flat">
          <PresetCard
            v-for="p in config.filteredPresets.value" :key="p.id"
            :preset="p"
            :selected="config.selectedPresetId.value === p.id"
            @select="config.selectedPresetId.value = $event"
          />
        </div>
      </template>

      <!-- 参数调节（始终展示，有参数时显示） -->
      <template v-if="config.selectedPreset.value && config.allParams.value.length > 0">
        <NDivider style="margin: 10px 0 8px;" />
        <div class="params-header">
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

        <!-- 全局参数（仅图标模式） -->
        <template v-if="config.assetType.value === 'icon' && config.globalParams.value.length > 0">
          <div class="param-group-label" :style="config.presetParams.value.length > 0 ? 'margin-top: 10px;' : ''">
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

      <!-- 查看 Prompt（折叠） -->
      <div v-if="config.finalPrompt.value" style="margin-top: 10px;">
        <NCollapse>
          <NCollapseItem :title="t('generate.viewPrompt')" name="prompt">
            <div class="prompt-preview">{{ config.finalPrompt.value }}</div>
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

  </div>
</template>

<style scoped>
.config-panel {
  display: flex;
  flex-direction: column;
}

.provider-row {
  display: flex;
  gap: 6px;
  margin-bottom: 12px;
}

.provider-select {
  flex: 0 0 auto;
  width: 140px;
}

.model-select {
  flex: 1;
  min-width: 0;
}

.section-label {
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 6px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.custom-size-row {
  display: flex;
  align-items: center;
}

.optional-tag {
  font-size: 10px;
  font-weight: 400;
  color: var(--text-color-3);
}

/* Icon 模式预设区：分类侧栏 + 网格 */
.preset-area {
  display: flex;
  border: 1px solid rgba(128, 128, 128, 0.12);
  border-radius: 8px;
  overflow: hidden;
  margin-bottom: 0;
  height: 280px;
}

.preset-grid-wrap {
  flex: 1;
  min-width: 0;
}

.preset-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 6px;
  padding: 6px;
}

/* Banner/Screenshot 模式预设网格（无侧栏） */
.preset-grid-flat {
  max-height: 200px;
  overflow-y: auto;
  margin-bottom: 0;
}

.params-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.param-group-label {
  font-size: 11px;
  color: var(--text-color-3);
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

.prompt-preview {
  font-size: 11px;
  color: var(--text-color-3);
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
