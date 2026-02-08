<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  NCard, NForm, NFormItem, NInput, NSelect, NButton,
  NDivider, NSpace, useMessage, NCollapse, NCollapseItem
} from 'naive-ui'
import { ConfigService } from '@wails/aicon/service'

const { t, locale } = useI18n()
const message = useMessage()

const form = ref({
  provider: 'google',
  // Google Gemini
  api_key: '',
  api_url: '',
  model: 'gemini-2.5-flash-image',
  // OpenRouter
  openrouter_api_key: '',
  openrouter_model: 'google/gemini-2.5-flash-image',
  // Custom
  custom_api_key: '',
  custom_api_url: '',
  custom_model: '',
  // Proxy
  proxy_type: 'none',
  proxy_addr: '',
  // General
  language: 'zh-CN',
  theme: 'system',
})

const providerOptions = [
  { label: 'Google Gemini', value: 'google' },
  { label: 'OpenRouter', value: 'openrouter' },
  { label: 'Custom', value: 'custom' },
]

const proxyOptions = [
  { label: 'None', value: 'none' },
  { label: 'HTTP', value: 'http' },
  { label: 'SOCKS5', value: 'socks5' },
]

const langOptions = [
  { label: 'Chinese', value: 'zh-CN' },
  { label: 'English', value: 'en-US' },
]

const themeOptions = [
  { label: t('settings.themeSystem'), value: 'system' },
  { label: t('settings.themeLight'), value: 'light' },
  { label: t('settings.themeDark'), value: 'dark' },
]

const geminiModels = [
  { label: 'Gemini 2.5 Flash Image', value: 'gemini-2.5-flash-image' },
  { label: 'Gemini 2.5 Flash Image Preview', value: 'gemini-2.5-flash-image-preview' },
  { label: 'Gemini 3 Pro Image Preview', value: 'gemini-3-pro-image-preview' },
]

const openrouterModels = [
  { label: 'Gemini 2.5 Flash Image', value: 'google/gemini-2.5-flash-image' },
  { label: 'Gemini 3 Pro Image Preview', value: 'google/gemini-3-pro-image-preview' },
  { label: 'GPT-5 Image', value: 'openai/gpt-5-image' },
  { label: 'Seedream 4.5', value: 'bytedance/seedream-4.5' },
]

const expandedNames = ref<string[]>(['google', 'openrouter', 'custom'])

// 代理测试
const proxyTesting = ref(false)

onMounted(async () => {
  try {
    const cfg = await ConfigService.GetAll()
    Object.keys(form.value).forEach(key => {
      if (cfg[key] !== undefined && cfg[key] !== '') {
        (form.value as any)[key] = cfg[key]
      }
    })
  } catch (e) {
    console.error('load config:', e)
  }
})

async function handleSave() {
  try {
    await ConfigService.SaveAll(form.value)
    // 同步语言
    locale.value = form.value.language
    // 同步主题
    const aicon = (window as any).__aicon
    if (aicon) {
      if (form.value.theme === 'dark') aicon.isDark.value = true
      else if (form.value.theme === 'light') aicon.isDark.value = false
      else aicon.isDark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
    }
    message.success(t('settings.saved'))
  } catch (e: any) {
    message.error(e?.message || String(e))
  }
}

async function handleTestProxy() {
  proxyTesting.value = true
  try {
    const ms = await ConfigService.TestProxy(
      form.value.proxy_type,
      form.value.proxy_addr,
      ''
    )
    message.success(t('settings.proxySuccess', { ms }))
  } catch (e: any) {
    message.error(t('settings.proxyFailed', { error: e?.message || String(e) }))
  } finally {
    proxyTesting.value = false
  }
}
</script>

<template>
  <div style="max-width: 640px; margin: 0 auto;">
    <h2 style="margin-bottom: 20px;">{{ t('settings.title') }}</h2>

    <!-- 当前供应商选择 -->
    <NCard size="small" style="margin-bottom: 16px;">
      <template #header>{{ t('settings.activeProvider') }}</template>
      <NForm label-placement="left" label-width="120">
        <NFormItem :label="t('settings.provider')">
          <NSelect v-model:value="form.provider" :options="providerOptions" />
        </NFormItem>
      </NForm>
    </NCard>

    <!-- 所有供应商配置展开显示 -->
    <NCollapse v-model:expanded-names="expandedNames" style="margin-bottom: 16px;">
      <!-- Google Gemini -->
      <NCollapseItem :title="t('settings.googleSection')" name="google">
        <NCard size="small" :bordered="false">
          <NForm label-placement="left" label-width="100">
            <NFormItem :label="t('settings.apiKey')">
              <NInput v-model:value="form.api_key" type="password" show-password-on="click" placeholder="AIza..." />
            </NFormItem>
            <NFormItem :label="t('settings.apiUrl')">
              <NInput v-model:value="form.api_url" placeholder="https://generativelanguage.googleapis.com" />
            </NFormItem>
            <NFormItem :label="t('settings.model')">
              <NSelect v-model:value="form.model" :options="geminiModels" filterable tag />
            </NFormItem>
          </NForm>
        </NCard>
      </NCollapseItem>

      <!-- OpenRouter -->
      <NCollapseItem :title="t('settings.openrouterSection')" name="openrouter">
        <NCard size="small" :bordered="false">
          <NForm label-placement="left" label-width="100">
            <NFormItem :label="t('settings.apiKey')">
              <NInput v-model:value="form.openrouter_api_key" type="password" show-password-on="click" placeholder="sk-or-..." />
            </NFormItem>
            <NFormItem :label="t('settings.model')">
              <NSelect v-model:value="form.openrouter_model" :options="openrouterModels" filterable tag />
            </NFormItem>
          </NForm>
        </NCard>
      </NCollapseItem>

      <!-- Custom -->
      <NCollapseItem :title="t('settings.customSection')" name="custom">
        <NCard size="small" :bordered="false">
          <NForm label-placement="left" label-width="100">
            <NFormItem :label="t('settings.apiUrl')">
              <NInput v-model:value="form.custom_api_url" placeholder="https://your-api.com" />
            </NFormItem>
            <NFormItem :label="t('settings.apiKey')">
              <NInput v-model:value="form.custom_api_key" type="password" show-password-on="click" />
            </NFormItem>
            <NFormItem :label="t('settings.model')">
              <NInput v-model:value="form.custom_model" placeholder="model-name" />
            </NFormItem>
          </NForm>
        </NCard>
      </NCollapseItem>
    </NCollapse>

    <!-- 代理 -->
    <NCard size="small" style="margin-bottom: 16px;">
      <template #header>{{ t('settings.networkProxy') }}</template>
      <NForm label-placement="left" label-width="120">
        <NFormItem :label="t('settings.proxyType')">
          <NSelect v-model:value="form.proxy_type" :options="proxyOptions" />
        </NFormItem>
        <NFormItem :label="t('settings.proxyAddr')" v-if="form.proxy_type !== 'none'">
          <NInput v-model:value="form.proxy_addr" :placeholder="t('settings.proxyPlaceholder')" />
        </NFormItem>
        <NFormItem label=" ">
          <NButton
            size="small"
            :loading="proxyTesting"
            :disabled="proxyTesting"
            @click="handleTestProxy"
          >
            {{ proxyTesting ? t('settings.proxyTesting') : t('settings.proxyTest') }}
          </NButton>
        </NFormItem>
      </NForm>
    </NCard>

    <!-- 通用 -->
    <NCard size="small" style="margin-bottom: 16px;">
      <template #header>{{ t('settings.general') }}</template>
      <NForm label-placement="left" label-width="120">
        <NFormItem :label="t('settings.language')">
          <NSelect v-model:value="form.language" :options="langOptions" />
        </NFormItem>
        <NFormItem :label="t('settings.theme')">
          <NSelect v-model:value="form.theme" :options="themeOptions" />
        </NFormItem>
      </NForm>
    </NCard>

    <NButton type="primary" block size="large" @click="handleSave">
      {{ t('settings.save') }}
    </NButton>
  </div>
</template>
