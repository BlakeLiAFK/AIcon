import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { PresetService, ConfigService, ExportService } from '@wails/aicon/service'
import type { Preset } from '@wails/aicon/internal/database'
import type { Category } from '@wails/aicon/internal/preset'
import type { AssetSpecInfo } from '@wails/aicon/service'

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

// 素材类型
export type AssetType = 'icon' | 'banner' | 'screenshot'

export function useGenerateConfig() {
  const { locale } = useI18n()

  // 素材类型（图标 / Banner / 截图包装）
  const assetType = ref<AssetType>('icon')

  // 模式
  const mode = ref<'preset' | 'custom'>('preset')
  const subject = ref('')
  const customPrompt = ref('')
  const selectedPresetId = ref<number | null>(null)
  const activeCategory = ref('all')
  const activeProvider = ref('google')

  // 目标规格（banner/screenshot 专用）；"custom" 表示自定义分辨率
  const targetSpec = ref('')

  // 自定义分辨率（targetSpec === 'custom' 时生效）
  const customWidth = ref(1024)
  const customHeight = ref(500)

  // 实际传给后端的 spec key（custom 时拼接为 "custom_WxH"）
  const actualTargetSpec = computed(() => {
    if (targetSpec.value === 'custom') {
      return `custom_${customWidth.value}x${customHeight.value}`
    }
    return targetSpec.value
  })

  // 参考图 base64（banner/screenshot 专用，可选）
  const refImageBase64 = ref('')

  // 数据
  const presets = ref<Preset[]>([])
  const categories = ref<Category[]>([])
  const globalParams = ref<ParamDef[]>([])
  const paramValues = ref<Record<string, number>>({})
  const assetSpecs = ref<AssetSpecInfo[]>([])

  const providerOptions = [
    { label: 'Google Gemini', value: 'google' },
    { label: 'OpenRouter', value: 'openrouter' },
    { label: 'Custom', value: 'custom' },
  ]

  // 各供应商支持的图像生成模型列表
  const geminiModels = [
    { label: 'Gemini 2.5 Flash Image', value: 'gemini-2.5-flash-image' },
    { label: 'Gemini 2.0 Flash Image Gen', value: 'gemini-2.0-flash-preview-image-generation' },
    { label: 'Gemini 2.0 Flash Exp', value: 'gemini-2.0-flash-exp' },
  ]
  const openrouterModels = [
    { label: 'Gemini 2.5 Flash Image', value: 'google/gemini-2.5-flash-image' },
    { label: 'Gemini 2.0 Flash Exp (Free)', value: 'google/gemini-2.0-flash-exp:free' },
  ]

  const activeModel = ref('')

  const modelOptions = computed(() => {
    if (activeProvider.value === 'google') return geminiModels
    if (activeProvider.value === 'openrouter') return openrouterModels
    // Custom：若已有配置模型则作为选项展示，否则返回空（用户自由输入）
    if (activeModel.value) return [{ label: activeModel.value, value: activeModel.value }]
    return []
  })

  // 当前 assetType 对应的规格列表
  const filteredAssetSpecs = computed(() => {
    return assetSpecs.value.filter(s => s.assetType === assetType.value)
  })

  // 初始化加载
  async function loadConfig() {
    try {
      const [p, c, cfg, gp, specs] = await Promise.all([
        PresetService.GetAll(),
        PresetService.GetCategories(),
        ConfigService.GetAll(),
        PresetService.GetGlobalParams(),
        ExportService.GetAssetSpecs(),
      ])
      presets.value = p || []
      categories.value = c || []
      assetSpecs.value = specs || []
      if (cfg.provider) activeProvider.value = cfg.provider
      // 加载当前供应商对应的模型配置
      if (cfg.provider === 'openrouter') {
        activeModel.value = cfg.openrouter_model || 'google/gemini-2.5-flash-image'
      } else if (cfg.provider === 'custom') {
        activeModel.value = cfg.custom_model || ''
      } else {
        activeModel.value = cfg.model || 'gemini-2.5-flash-image'
      }
      try { globalParams.value = JSON.parse(gp || '[]') }
      catch { globalParams.value = [] }
    } catch (e) {
      console.error('load config:', e)
    }
  }

  // 切换素材类型时重新加载对应预设和分类
  watch(assetType, async (type) => {
    activeCategory.value = 'all'
    selectedPresetId.value = null
    targetSpec.value = ''
    customWidth.value = 1024
    customHeight.value = 500
    refImageBase64.value = ''
    try {
      if (type === 'icon') {
        const [p, c] = await Promise.all([
          PresetService.GetAll(),
          PresetService.GetCategories(),
        ])
        presets.value = p || []
        categories.value = c || []
      } else {
        const [p, c] = await Promise.all([
          PresetService.GetAssetPresets(type),
          PresetService.GetAssetCategories(type),
        ])
        presets.value = p || []
        categories.value = c || []
      }
    } catch (e) {
      console.error('reload presets:', e)
    }
  })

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

  // 合并参数（banner/screenshot 类型不使用全局参数，避免重复 mood 等）
  const allParams = computed<ParamDef[]>(() => {
    if (assetType.value !== 'icon') return presetParams.value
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
    if (!selectedPreset.value) return ''
    // 图标模式需要填写主题
    if (assetType.value === 'icon' && !subject.value) return ''
    let prompt = selectedPreset.value.promptTmpl.replace('{subject}', subject.value)
    for (const param of allParams.value) {
      const idx = paramValues.value[param.key] ?? param.default
      const option = param.options[idx]
      if (option) prompt = prompt.replace(`{${param.key}}`, option.value)
    }
    return prompt
  })

  // 清除参考图
  function clearRefImage() {
    refImageBase64.value = ''
  }

  // 显示辅助
  const presetName = (p: Preset) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
  const categoryName = (c: Category) => locale.value === 'zh-CN' ? c.nameZh : c.nameEn
  const paramName = (p: ParamDef) => locale.value === 'zh-CN' ? p.nameZh : p.nameEn
  const optionLabel = (o: ParamOption) => locale.value === 'zh-CN' ? o.labelZh : o.labelEn

  // 规格显示名
  const specName = (s: AssetSpecInfo) => locale.value === 'zh-CN' ? s.nameZh : s.nameEn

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
    // 切换供应商时同步模型默认值
    if (val === 'google') activeModel.value = 'gemini-2.5-flash-image'
    else if (val === 'openrouter') activeModel.value = 'google/gemini-2.5-flash-image'
    else activeModel.value = ''
  }

  // 切换模型（持久化到对应供应商配置键）
  async function handleModelChange(val: string) {
    activeModel.value = val
    const key = activeProvider.value === 'openrouter' ? 'openrouter_model'
      : activeProvider.value === 'custom' ? 'custom_model' : 'model'
    try { await ConfigService.Set(key, val) } catch (e) { console.error(e) }
  }

  return {
    assetType, mode, subject, customPrompt, selectedPresetId, activeCategory, activeProvider,
    activeModel, modelOptions,
    targetSpec, customWidth, customHeight, actualTargetSpec, refImageBase64,
    presets, categories, globalParams, paramValues, providerOptions, assetSpecs,
    filteredPresets, filteredAssetSpecs, selectedPreset, presetParams, allParams, finalPrompt,
    presetName, categoryName, paramName, optionLabel, specName,
    sliderMarks, sliderFormatTooltip, resetParams, handleProviderChange, handleModelChange, clearRefImage,
    loadConfig,
  }
}
