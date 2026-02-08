<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter, useRoute } from 'vue-router'
import {
  NConfigProvider, NLayout, NLayoutSider, NLayoutContent,
  NMenu, NSpace, NButton, NMessageProvider,
  darkTheme, zhCN, enUS, dateZhCN, dateEnUS
} from 'naive-ui'
import type { MenuOption } from 'naive-ui'
import { h } from 'vue'
import { ConfigService } from '@wails/aicon/service'

const { t, locale } = useI18n()
const router = useRouter()
const route = useRoute()
const isDark = ref(false)
const configLoaded = ref(false)

// 加载配置
onMounted(async () => {
  try {
    const cfg = await ConfigService.GetAll()
    if (cfg.language) locale.value = cfg.language
    if (cfg.theme === 'dark') isDark.value = true
    else if (cfg.theme === 'light') isDark.value = false
    else isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
  } catch (e) {
    isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
  }
  configLoaded.value = true
})

const naiveLocale = computed(() => locale.value === 'zh-CN' ? zhCN : enUS)
const naiveDateLocale = computed(() => locale.value === 'zh-CN' ? dateZhCN : dateEnUS)
const theme = computed(() => isDark.value ? darkTheme : null)

const activeKey = computed(() => {
  const name = route.name as string
  return name || 'generate'
})

function renderIcon(text: string) {
  const icons: Record<string, string> = {
    generate: '\u2728',
    history: '\u23F3',
    settings: '\u2699',
  }
  return () => h('span', { style: 'font-size: 16px; margin-right: 4px;' }, icons[text] || '')
}

const menuOptions = computed<MenuOption[]>(() => [
  { label: t('nav.generate'), key: 'generate', icon: renderIcon('generate') },
  { label: t('nav.history'), key: 'history', icon: renderIcon('history') },
  { label: t('nav.settings'), key: 'settings', icon: renderIcon('settings') },
])

function handleMenuUpdate(key: string) {
  router.push({ name: key })
}

function toggleLang() {
  locale.value = locale.value === 'zh-CN' ? 'en-US' : 'zh-CN'
  ConfigService.Set('language', locale.value).catch(() => {})
}

function toggleTheme() {
  isDark.value = !isDark.value
  const t = isDark.value ? 'dark' : 'light'
  ConfigService.Set('theme', t).catch(() => {})
}

// 暴露主题状态给子组件
;(window as any).__aicon = { isDark, locale }
</script>

<template>
  <NConfigProvider :theme="theme" :locale="naiveLocale" :date-locale="naiveDateLocale" v-if="configLoaded">
    <NMessageProvider>
    <NLayout has-sider style="height: 100vh;">
      <NLayoutSider
        bordered
        :width="180"
        :collapsed-width="0"
        show-trigger="bar"
        style="padding-top: 50px;"
        class="titlebar-drag"
      >
        <div class="titlebar-no-drag">
          <div style="padding: 16px 20px 8px; font-size: 20px; font-weight: 700; letter-spacing: -0.5px;">
            AIcon
          </div>
          <NMenu
            :options="menuOptions"
            :value="activeKey"
            @update:value="handleMenuUpdate"
          />
          <div style="position: absolute; bottom: 16px; left: 16px;">
            <NSpace>
              <NButton quaternary size="small" @click="toggleLang">
                {{ locale === 'zh-CN' ? 'EN' : 'CN' }}
              </NButton>
              <NButton quaternary size="small" @click="toggleTheme">
                {{ isDark ? '\u2600' : '\u263D' }}
              </NButton>
            </NSpace>
          </div>
        </div>
      </NLayoutSider>
      <NLayoutContent style="padding: 50px 24px 24px 24px; overflow-y: auto;" class="titlebar-drag">
        <div class="titlebar-no-drag">
          <router-view v-slot="{ Component }">
            <keep-alive>
              <component :is="Component" />
            </keep-alive>
          </router-view>
        </div>
      </NLayoutContent>
    </NLayout>
    </NMessageProvider>
  </NConfigProvider>
</template>

<style>
body {
  margin: 0;
}
</style>
