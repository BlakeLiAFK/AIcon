package preset

import "aicon/internal/database"

// bannerTemplates banner 素材预设模板
func bannerTemplates() []database.Preset {
	return []database.Preset{
		// ===== abstract 抽象 =====
		{
			NameZh: "数据流汇聚", NameEn: "Data Flow Convergence",
			Category: "abstract", AssetType: "banner",
			PromptTmpl: "Abstract wide marketing banner: glowing data streams and particle flows converging from left and right sides toward a central luminous analysis hub. {background} {palette} {mood}",
			Tags: "data,flow,abstract,saas",
			Params: `[
				{"key":"background","nameZh":"背景风格","nameEn":"Background","type":"slider","default":1,"options":[
					{"labelZh":"深海蓝","labelEn":"Deep Navy","value":"Deep navy blue gradient background with subtle grid overlay."},
					{"labelZh":"深空紫","labelEn":"Deep Space","value":"Deep indigo to dark purple gradient background with faint star-like dots."},
					{"labelZh":"午夜黑","labelEn":"Midnight","value":"Near-black background with very subtle dark blue undertones."}
				]},
				{"key":"palette","nameZh":"强调色","nameEn":"Accent Color","type":"slider","default":0,"options":[
					{"labelZh":"青绿色","labelEn":"Electric Teal","value":"Electric teal and cyan accent colors on glowing elements."},
					{"labelZh":"紫罗兰","labelEn":"Violet","value":"Bright violet and purple accent colors on glowing elements."},
					{"labelZh":"橙金色","labelEn":"Amber Gold","value":"Warm amber and gold accent colors on glowing elements."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":0,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool and precise."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral and balanced."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone leans slightly warm with energy."}
				]}
			]`,
		},
		{
			NameZh: "雷达全景扫描", NameEn: "Radar Panorama",
			Category: "abstract", AssetType: "banner",
			PromptTmpl: "Wide panoramic banner: concentric scanning radar arcs sweeping across the composition, multiple glowing data nodes highlighted at detection points. {background} {palette} {mood}",
			Tags: "radar,scan,abstract,tech",
			Params: `[
				{"key":"background","nameZh":"背景风格","nameEn":"Background","type":"slider","default":0,"options":[
					{"labelZh":"深靛蓝","labelEn":"Deep Indigo","value":"Deep indigo to dark background with subtle world map topology."},
					{"labelZh":"深空黑","labelEn":"Dark Space","value":"Deep dark background with minimal network topology lines."},
					{"labelZh":"军绿暗调","labelEn":"Military Dark","value":"Very dark olive-toned background suggesting tactical display."}
				]},
				{"key":"palette","nameZh":"强调色","nameEn":"Accent Color","type":"slider","default":0,"options":[
					{"labelZh":"翠绿扫描","labelEn":"Vibrant Cyan","value":"Vibrant cyan and bright teal scanning lines with glowing nodes."},
					{"labelZh":"橙色警报","labelEn":"Alert Orange","value":"Alert orange and yellow scanning lines with intense glowing nodes."},
					{"labelZh":"紫光扫描","labelEn":"Purple Scan","value":"Electric purple scanning arcs with violet node highlights."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":0,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool and precise."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral and balanced."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone leans slightly warm with energy."}
				]}
			]`,
		},
		{
			NameZh: "对比面板连接", NameEn: "Comparison Panels",
			Category: "abstract", AssetType: "banner",
			PromptTmpl: "Wide banner: two side-by-side translucent glassmorphism panels with abstract chart silhouettes inside, connected by flowing light trails to a central glowing document or briefing icon. {background} {palette} {mood}",
			Tags: "compare,panel,glass,abstract",
			Params: `[
				{"key":"background","nameZh":"背景风格","nameEn":"Background","type":"slider","default":0,"options":[
					{"labelZh":"深蓝简约","labelEn":"Deep Blue","value":"Dark blue background with very subtle gradient from center."},
					{"labelZh":"深紫神秘","labelEn":"Deep Purple","value":"Dark purple background with faint radial glow from center."},
					{"labelZh":"纯黑高端","labelEn":"Pure Black","value":"Near-black background for maximum contrast."}
				]},
				{"key":"palette","nameZh":"强调色","nameEn":"Accent Color","type":"slider","default":0,"options":[
					{"labelZh":"青白光效","labelEn":"Teal & White","value":"Teal and white accent colors on connecting light trails and panel borders."},
					{"labelZh":"紫蓝渐变","labelEn":"Purple & Blue","value":"Purple and blue gradient on connecting trails and panel elements."},
					{"labelZh":"金橙活力","labelEn":"Gold & Orange","value":"Gold and orange accent on connecting light trails and highlights."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":0,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool and precise."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral and balanced."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone leans slightly warm with energy."}
				]}
			]`,
		},

		// ===== tech 科技 =====
		{
			NameZh: "网络拓扑", NameEn: "Network Topology",
			Category: "tech", AssetType: "banner",
			PromptTmpl: "Wide tech banner: interconnected network nodes and edges forming a dynamic topology graph across the wide frame. Nodes glow at varying intensities. {background} {palette} {mood}",
			Tags: "network,topology,nodes,tech",
			Params: `[
				{"key":"background","nameZh":"背景风格","nameEn":"Background","type":"slider","default":0,"options":[
					{"labelZh":"深蓝科技","labelEn":"Deep Blue Tech","value":"Dark navy blue background with very fine grid lines."},
					{"labelZh":"暗碳纤维","labelEn":"Dark Carbon","value":"Very dark near-black background with subtle carbon texture."},
					{"labelZh":"深空背景","labelEn":"Deep Space","value":"Deep space dark background with faint galaxy-like gradients."}
				]},
				{"key":"palette","nameZh":"节点颜色","nameEn":"Node Color","type":"slider","default":0,"options":[
					{"labelZh":"蓝青交替","labelEn":"Blue & Cyan","value":"Blue and cyan alternating node glow colors with white edge lines."},
					{"labelZh":"绿色矩阵","labelEn":"Matrix Green","value":"Bright green node points with green edge lines suggesting digital matrix."},
					{"labelZh":"橙红热力","labelEn":"Heat Orange","value":"Orange and red nodes of varying intensity like a heat map."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":0,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool and technical."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral and balanced."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone leans warm with energy."}
				]}
			]`,
		},

		// ===== gradient 渐变 =====
		{
			NameZh: "流动渐变波浪", NameEn: "Fluid Gradient Waves",
			Category: "gradient", AssetType: "banner",
			PromptTmpl: "Wide banner: fluid abstract gradient waves flowing horizontally across the frame with smooth color transitions. Soft organic shapes. {palette} Minimal and modern. {mood}",
			Tags: "gradient,wave,fluid,modern",
			Params: `[
				{"key":"palette","nameZh":"渐变色方案","nameEn":"Gradient Palette","type":"slider","default":0,"options":[
					{"labelZh":"极光蓝绿","labelEn":"Aurora Blue-Teal","value":"From deep blue through electric teal to soft cyan gradient palette."},
					{"labelZh":"紫粉温柔","labelEn":"Purple-Pink","value":"From deep purple through violet to soft pink gradient palette."},
					{"labelZh":"橙红暮色","labelEn":"Sunset Orange","value":"From deep red through warm orange to golden amber gradient palette."},
					{"labelZh":"森林翠绿","labelEn":"Forest Green","value":"From dark emerald through vivid green to bright lime gradient palette."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":1,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool and serene."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral and balanced."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone is warm and energetic."}
				]}
			]`,
		},

		// ===== geometric 几何 =====
		{
			NameZh: "低多边形景观", NameEn: "Low Poly Landscape",
			Category: "geometric", AssetType: "banner",
			PromptTmpl: "Wide banner: low-poly geometric abstract landscape with triangulated facets forming a wide panoramic composition. {palette} Sharp geometric edges with no smoothing. {mood}",
			Tags: "lowpoly,geometric,polygon,abstract",
			Params: `[
				{"key":"palette","nameZh":"色彩方案","nameEn":"Color Palette","type":"slider","default":0,"options":[
					{"labelZh":"蓝色极地","labelEn":"Arctic Blue","value":"Arctic blue and icy white palette with teal accents."},
					{"labelZh":"橙紫黄昏","labelEn":"Twilight","value":"Deep purple and warm orange twilight palette."},
					{"labelZh":"绿色森林","labelEn":"Forest","value":"Deep forest green and emerald palette."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":1,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone is warm."}
				]}
			]`,
		},

		// ===== glow 发光 =====
		{
			NameZh: "量子光晕", NameEn: "Quantum Glow",
			Category: "glow", AssetType: "banner",
			PromptTmpl: "Wide dark banner: abstract glowing orbs and light trails floating in deep space, soft bokeh and lens flare effects, quantum energy aesthetic. {palette} {mood}",
			Tags: "glow,orb,light,space,dark",
			Params: `[
				{"key":"palette","nameZh":"光晕颜色","nameEn":"Glow Color","type":"slider","default":0,"options":[
					{"labelZh":"青蓝极光","labelEn":"Aurora Teal","value":"Teal and electric blue glowing orbs and trails."},
					{"labelZh":"紫色梦幻","labelEn":"Purple Dream","value":"Violet and magenta glowing orbs and energy trails."},
					{"labelZh":"橙金烈焰","labelEn":"Golden Flame","value":"Golden orange and amber glowing orbs and trails."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":0,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The overall tone is cool and mysterious."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The tone is warm and energetic."}
				]}
			]`,
		},
	}
}
