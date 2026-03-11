<script setup lang="ts">
import type { Preset } from '@wails/aicon/internal/database'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  preset: Preset
  selected: boolean
}>()

const emit = defineEmits<{
  select: [id: number]
}>()

const { locale } = useI18n()

// 分类 -> CSS 渐变色块映射
const categoryColors: Record<string, string> = {
  flat: 'linear-gradient(135deg, #4FC3F7, #29B6F6)',
  '3d': 'linear-gradient(135deg, #FF7043, #F4511E)',
  skeuomorphic: 'linear-gradient(135deg, #8D6E63, #6D4C41)',
  neumorphism: 'linear-gradient(135deg, #CFD8DC, #B0BEC5)',
  glassmorphism: 'linear-gradient(135deg, rgba(100,180,255,0.6) 0%, rgba(200,230,255,0.3) 100%)',
  minimal: 'linear-gradient(135deg, #90A4AE, #78909C)',
  gradient: 'linear-gradient(135deg, #667eea, #764ba2)',
  dark: 'linear-gradient(135deg, #37474F, #263238)',
  monochrome: 'linear-gradient(135deg, #757575, #424242)',
  glow: 'linear-gradient(135deg, #FFD54F, #FF6F00)',
  line: 'linear-gradient(135deg, #42A5F5, #1E88E5)',
  handdrawn: 'linear-gradient(135deg, #BCAAA4, #795548)',
  pixel: 'linear-gradient(135deg, #66BB6A, #2E7D32)',
  cartoon: 'linear-gradient(135deg, #FF8A65, #E64A19)',
  abstract: 'linear-gradient(135deg, #CE93D8, #7B1FA2)',
  material: 'linear-gradient(135deg, #A1887F, #4E342E)',
  paper: 'linear-gradient(135deg, #FFE0B2, #E65100)',
  cultural: 'linear-gradient(135deg, #EF9A9A, #C62828)',
  retro: 'linear-gradient(135deg, #FFCC80, #E65100)',
  tech: 'linear-gradient(135deg, #26C6DA, #006064)',
  nature: 'linear-gradient(135deg, #A5D6A7, #2E7D32)',
  fantasy: 'linear-gradient(135deg, #E1BEE7, #6A1B9A)',
  logo: 'linear-gradient(135deg, #7986CB, #283593)',
  emoji: 'linear-gradient(135deg, #FFF176, #F9A825)',
  game: 'linear-gradient(135deg, #EF5350, #B71C1C)',
  food: 'linear-gradient(135deg, #FFAB91, #BF360C)',
  season: 'linear-gradient(135deg, #80CBC4, #004D40)',
  typography: 'linear-gradient(135deg, #B0BEC5, #37474F)',
  photo: 'linear-gradient(135deg, #9FA8DA, #1A237E)',
  pattern: 'linear-gradient(135deg, #80DEEA, #006064)',
  // Banner/Screenshot 分类
  abstract_banner: 'linear-gradient(135deg, #CE93D8, #7B1FA2)',
  geometric: 'linear-gradient(135deg, #80CBC4, #1565C0)',
  clean: 'linear-gradient(135deg, #E8EAF6, #90A4AE)',
  scene: 'linear-gradient(135deg, #A5D6A7, #1B5E20)',
}

function getColor(category: string): string {
  return categoryColors[category] || 'linear-gradient(135deg, #90A4AE, #607D8B)'
}

function getName(): string {
  return locale.value === 'zh-CN' ? props.preset.nameZh : props.preset.nameEn
}
</script>

<template>
  <div
    class="preset-card"
    :class="{ selected }"
    @click="emit('select', preset.id)"
  >
    <div
      class="color-block"
      :style="{ background: getColor(preset.category) }"
    />
    <div class="card-name">{{ getName() }}</div>
  </div>
</template>

<style scoped>
.preset-card {
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  border: 2px solid transparent;
  transition: transform 0.15s ease, box-shadow 0.15s ease, border-color 0.15s ease;
  background: rgba(128, 128, 128, 0.05);
}

.preset-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
}

.preset-card.selected {
  border-color: var(--primary-color, #18a058);
  box-shadow: 0 0 0 1px var(--primary-color, #18a058);
}

.color-block {
  height: 52px;
  width: 100%;
}

.card-name {
  padding: 5px 6px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1.3;
  text-align: center;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
