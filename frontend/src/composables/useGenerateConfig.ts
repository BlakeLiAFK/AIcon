import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { PresetService, ConfigService } from '@wails/aicon/service'
import type { Preset } from '@wails/aicon/internal/database'
import type { Category } from '@wails/aicon/internal/preset'

// 参数选项
export interface ParamOption {
  labelZh: string
  labelEn: string
  value: string
}

// 参数定义
export interface ParamDef {
  key: string
  nameZh: string
  nameEn: string
  type: 'slider' | 'select'
  default: number
  options: ParamOption[]
}

export function useGenerateConfig() {
  const { locale } = useI18n()

  // 模式
  const mode = ref<'preset' | 'custom'>('preset')
  const subject = ref('')
  const customPrompt = ref('')
  const selectedPresetId = ref<number | null>(null)
  const activeCategory = ref('all')
  const activeProvider = ref('google')

  // 数据
  const presets = ref<Preset[]>([])
  const categories = ref<Category[]>([])
  const globalParams = ref<ParamDef[]>([])
  const paramValues = ref<Record<string, number>>({})

  const providerOptions = [
    { label: 'Google Gemini', value: 'google' },
    { label: 'OpenRouter', value: 'openrouter' },
    { label: 'Custom', value: 'custom' },
  ]

  // 初始化加载
  async function loadConfig() {
    try {
      const [p, c, cfg, gp] = await Promise.all([
        PresetService.GetAll(),
        PresetService.GetCategories(),
        ConfigService.GetAll(),
        PresetService.GetGlobalParams(),
      ])
      presets.value = p || []
      categories.value = c || []
      if (cfg.provider) activeProvider.value = cfg.provider
      try { globalParams.value = JSON.parse(gp || '[]') }
      catch { globalParams.value = [] }
    } catch (e) {
      console.error('load config:', e)
    }
  }

  // 过滤后的预设
  const filteredPresets = computed(() => {
    if (activeCategory.value === 'all') return presets.value
    return presets.value.filter(p => p.category === activeCategory.value)
  })

  // 当前选中预设
  const selectedPreset = computed(() => {
    if (!selectedPresetId.value) return null
    return presets.value.find(p => p.id === selectedPresetId.value) || null
  })

  // 预设专属参数
  const presetParams = computed<ParamDef[]>(() => {
    if (!selectedPreset.value?.params) return []
    try { return JSON.parse(selectedPreset.value.params) }
    catch { return [] }
  })

  // 合并参数
  const allParams = computed<ParamDef[]>(() => {
    return [...presetParams.value, ...globalParams.value]
  })

  // 选中预设时初始化参数默认值
  watch(selectedPresetId, () => {
    const vals: Record<string, number> = {}
    for (const p of allParams.value) vals[p.key] = p.default
    paramValues.value = vals
  })

  watch(globalParams, () => {
    if (selectedPresetId.value) {
      const vals = { ...paramValues.value }
      for (const p of globalParams.value) {
        if (!(p.key in vals)) vals[p.key] = p.default
      }
      paramValues.value = vals
    }
  })

  // 构造最终 prompt
  const finalPrompt = computed(() => {
    if (mode.value === 'custom') return customPrompt.value
    if (!selectedPreset.value || !subject.value) return ''
    let prompt = selectedPreset.value.promptTmpl.replace('{subject}', subject.value)
    for (const param of allParams.value) {
      const idx = paramValues.value[param.key] ?? param.default
      const option = param.options[idx]
      if (option) prompt = prompt.replace(`{${param.key}}`, option.value)
    }
    return prompt
  })

  // 显示辅助
  const presetName = (p: Preset) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
  const categoryName = (c: Category) => locale.value === 'zh-CN' ? c.nameZh : c.nameEn
  const paramName = (p: ParamDef) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
  const optionLabel = (o: ParamOption) => locale.value === 'zh-CN' ? o.labelZh : o.labelEn

  // slider 刻度
  function sliderMarks(param: ParamDef): Record<number, string> {
    const marks: Record<number, string> = {}
    param.options.forEach((o, i) => { marks[i] = optionLabel(o) })
    return marks
  }

  function sliderFormatTooltip(param: ParamDef) {
    return (v: number) => optionLabel(param.options[v] || param.options[0])
  }

  // 重置参数
  function resetParams() {
    const vals: Record<string, number> = {}
    for (const p of allParams.value) vals[p.key] = p.default
    paramValues.value = vals
  }

  // 切换供应商
  async function handleProviderChange(val: string) {
    activeProvider.value = val
    try { await ConfigService.Set('provider', val) } catch (e) { console.error(e) }
  }

  return {
    mode, subject, customPrompt, selectedPresetId, activeCategory, activeProvider,
    presets, categories, globalParams, paramValues, providerOptions,
    filteredPresets, selectedPreset, presetParams, allParams, finalPrompt,
    presetName, categoryName, paramName, optionLabel,
    sliderMarks, sliderFormatTooltip, resetParams, handleProviderChange,
    loadConfig,
  }
}
