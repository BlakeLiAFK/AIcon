<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { NScrollbar } from 'naive-ui'
import type { Category } from '@wails/aicon/internal/preset'

const props = defineProps<{
  categories: Category[]
  activeCategory: string
  presetCounts: Record<string, number>
}>()

const emit = defineEmits<{
  'update:activeCategory': [key: string]
}>()

const { locale } = useI18n()

// Icon 模式分类分组映射
const categoryGroups = [
  { label: { zh: '设计风格', en: 'Design' }, keys: ['flat', '3d', 'skeuomorphic', 'neumorphism', 'glassmorphism', 'minimal'] },
  { label: { zh: '色彩光影', en: 'Color' }, keys: ['gradient', 'dark', 'monochrome', 'glow'] },
  { label: { zh: '绘画艺术', en: 'Art' }, keys: ['line', 'handdrawn', 'pixel', 'cartoon', 'abstract'] },
  { label: { zh: '材质纸艺', en: 'Material' }, keys: ['material', 'paper'] },
  { label: { zh: '文化复古', en: 'Culture' }, keys: ['cultural', 'retro'] },
  { label: { zh: '科技', en: 'Tech' }, keys: ['tech'] },
  { label: { zh: '自然奇幻', en: 'Nature' }, keys: ['nature', 'fantasy'] },
  { label: { zh: '应用场景', en: 'Scenes' }, keys: ['logo', 'emoji', 'game', 'food', 'season'] },
  { label: { zh: '风格延伸', en: 'Extended' }, keys: ['typography', 'photo', 'pattern'] },
]

// 构建分类 key -> Category 映射
const categoryMap = computed(() => {
  const map: Record<string, Category> = {}
  for (const cat of props.categories) map[cat.key] = cat
  return map
})

// 按分组组织分类（仅包含实际存在的分类）
const groupedCategories = computed(() => {
  return categoryGroups
    .map(group => ({
      label: locale.value === 'zh-CN' ? group.label.zh : group.label.en,
      items: group.keys.filter(k => categoryMap.value[k]).map(k => categoryMap.value[k]),
    }))
    .filter(g => g.items.length > 0)
})

// 全部预设总数
const totalCount = computed(() => Object.values(props.presetCounts).reduce((a, b) => a + b, 0))

function catName(cat: Category) {
  return locale.value === 'zh-CN' ? cat.nameZh : cat.nameEn
}
</script>

<template>
  <NScrollbar class="category-sidebar">
    <!-- 全部 -->
    <div
      class="cat-item"
      :class="{ active: activeCategory === 'all' }"
      @click="emit('update:activeCategory', 'all')"
    >
      <span class="cat-name">{{ locale === 'zh-CN' ? '全部' : 'All' }}</span>
      <span class="cat-count">{{ totalCount }}</span>
    </div>

    <!-- 分组 -->
    <template v-for="group in groupedCategories" :key="group.label">
      <div class="group-label">{{ group.label }}</div>
      <div
        v-for="cat in group.items" :key="cat.key"
        class="cat-item"
        :class="{ active: activeCategory === cat.key }"
        @click="emit('update:activeCategory', cat.key)"
      >
        <span class="cat-name">{{ catName(cat) }}</span>
        <span v-if="presetCounts[cat.key]" class="cat-count">{{ presetCounts[cat.key] }}</span>
      </div>
    </template>
  </NScrollbar>
</template>

<style scoped>
.category-sidebar {
  width: 72px;
  flex-shrink: 0;
  border-right: 1px solid rgba(128, 128, 128, 0.12);
}

.group-label {
  font-size: 10px;
  font-weight: 600;
  color: rgba(128, 128, 128, 0.5);
  padding: 8px 8px 3px;
  text-transform: uppercase;
  letter-spacing: 0.4px;
  user-select: none;
}

.cat-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 5px 8px;
  cursor: pointer;
  border-radius: 0;
  position: relative;
  transition: background 0.15s;
  border-left: 3px solid transparent;
}

.cat-item:hover {
  background: rgba(128, 128, 128, 0.06);
}

.cat-item.active {
  border-left-color: var(--primary-color, #18a058);
  background: rgba(128, 128, 128, 0.08);
}

.cat-name {
  font-size: 12px;
  line-height: 1.3;
  color: inherit;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cat-item.active .cat-name {
  color: var(--primary-color, #18a058);
  font-weight: 600;
}

.cat-count {
  font-size: 10px;
  color: rgba(128, 128, 128, 0.5);
  flex-shrink: 0;
  margin-left: 2px;
}
</style>
