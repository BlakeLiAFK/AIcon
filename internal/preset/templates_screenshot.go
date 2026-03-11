package preset

import "aicon/internal/database"

// screenshotTemplates screenshot 素材预设模板
func screenshotTemplates() []database.Preset {
	return []database.Preset{
		// ===== clean 简洁 =====
		{
			NameZh: "极简白底", NameEn: "Clean White",
			Category: "clean", AssetType: "screenshot",
			PromptTmpl: "App store screenshot marketing graphic: clean white or very light background, app screenshot content prominently displayed in center. {frame} Minimal design, professional. {mood}",
			Tags: "clean,white,minimal,professional",
			Params: `[
				{"key":"frame","nameZh":"设备框架","nameEn":"Device Frame","type":"slider","default":1,"options":[
					{"labelZh":"无框架","labelEn":"No Frame","value":"The screenshot fills the frame without any device border."},
					{"labelZh":"细线边框","labelEn":"Thin Border","value":"A very thin subtle rounded border surrounds the screenshot."},
					{"labelZh":"完整手机框","labelEn":"Full Phone","value":"The screenshot is shown inside a realistic phone device frame with rounded corners."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":2,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The accent elements have cool blue tones."},
					{"labelZh":"偏冷","labelEn":"Slightly Cool","value":"The accent elements lean slightly cool."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The overall tone is neutral and clean."},
					{"labelZh":"偏暖","labelEn":"Slightly Warm","value":"The accent elements lean slightly warm."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The accent elements have warm tones."}
				]}
			]`,
		},
		{
			NameZh: "深色沉浸", NameEn: "Dark Immersive",
			Category: "clean", AssetType: "screenshot",
			PromptTmpl: "App store screenshot marketing graphic: deep dark background, app screenshot centered with glowing edge highlight effect. {frame} Premium dark aesthetic. {mood}",
			Tags: "dark,immersive,glow,premium",
			Params: `[
				{"key":"frame","nameZh":"设备框架","nameEn":"Device Frame","type":"slider","default":2,"options":[
					{"labelZh":"无框架","labelEn":"No Frame","value":"The screenshot sits directly on the dark background."},
					{"labelZh":"发光边框","labelEn":"Glow Border","value":"A subtle glowing border outlines the screenshot edges."},
					{"labelZh":"完整手机框","labelEn":"Full Phone","value":"The screenshot is inside a dark glossy phone device frame."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":0,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The glow and accent colors are cool teal and blue."},
					{"labelZh":"偏冷","labelEn":"Slightly Cool","value":"The accent colors lean slightly cool."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The color temperature is neutral."},
					{"labelZh":"偏暖","labelEn":"Slightly Warm","value":"The accent colors lean warm."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The glow and accent colors are warm amber and orange."}
				]}
			]`,
		},

		// ===== gradient 渐变 =====
		{
			NameZh: "渐变光晕背景", NameEn: "Gradient Glow Background",
			Category: "gradient", AssetType: "screenshot",
			PromptTmpl: "App store screenshot marketing graphic: rich gradient background with soft radial glow, app screenshot displayed prominently in center. {palette} {frame} Professional and vibrant. {mood}",
			Tags: "gradient,glow,colorful,vibrant",
			Params: `[
				{"key":"palette","nameZh":"渐变色方案","nameEn":"Gradient","type":"slider","default":0,"options":[
					{"labelZh":"蓝紫渐变","labelEn":"Blue-Purple","value":"From deep blue to vibrant purple gradient background."},
					{"labelZh":"青绿渐变","labelEn":"Teal-Green","value":"From deep teal to bright green gradient background."},
					{"labelZh":"橙红渐变","labelEn":"Orange-Red","value":"From deep orange to vivid red gradient background."},
					{"labelZh":"粉紫渐变","labelEn":"Pink-Purple","value":"From rose pink to deep purple gradient background."}
				]},
				{"key":"frame","nameZh":"设备框架","nameEn":"Device Frame","type":"slider","default":1,"options":[
					{"labelZh":"无框架","labelEn":"No Frame","value":"The screenshot floats on the gradient without device border."},
					{"labelZh":"白色边框","labelEn":"White Border","value":"A clean white rounded border surrounds the screenshot."},
					{"labelZh":"手机框架","labelEn":"Phone Frame","value":"The screenshot is shown inside a phone frame with matching or contrasting color."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":1,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The gradient is cool-toned."},
					{"labelZh":"中性","labelEn":"Neutral","value":"The gradient is balanced."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The gradient is warm-toned."}
				]}
			]`,
		},

		// ===== minimal 极简 =====
		{
			NameZh: "极简浮动卡片", NameEn: "Minimal Float Card",
			Category: "minimal", AssetType: "screenshot",
			PromptTmpl: "App store screenshot marketing graphic: very minimal light background, screenshot presented as a floating card with subtle shadow. Almost no decoration. {palette} Ultra clean layout. {mood}",
			Tags: "minimal,float,card,shadow,clean",
			Params: `[
				{"key":"palette","nameZh":"背景色调","nameEn":"Background Tone","type":"slider","default":0,"options":[
					{"labelZh":"纯白","labelEn":"Pure White","value":"Pure white background with very faint shadow under the card."},
					{"labelZh":"浅灰","labelEn":"Light Gray","value":"Very light gray background with soft shadow."},
					{"labelZh":"浅米色","labelEn":"Warm Off-White","value":"Warm off-white cream background with soft shadow."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":2,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"Any accent elements are cool-toned."},
					{"labelZh":"偏冷","labelEn":"Slightly Cool","value":"Accent elements lean slightly cool."},
					{"labelZh":"中性","labelEn":"Neutral","value":"Neutral and clean color temperature."},
					{"labelZh":"偏暖","labelEn":"Slightly Warm","value":"Accent elements lean slightly warm."},
					{"labelZh":"暖色","labelEn":"Warm","value":"Any accent elements are warm-toned."}
				]}
			]`,
		},

		// ===== scene 场景 =====
		{
			NameZh: "使用场景包装", NameEn: "Lifestyle Scene",
			Category: "scene", AssetType: "screenshot",
			PromptTmpl: "App store screenshot marketing graphic: the app screenshot is placed in a stylized lifestyle or workspace environment scene. Phone appears to be held or placed naturally in context. {scene} Professional and aspirational. {mood}",
			Tags: "scene,lifestyle,context,environment",
			Params: `[
				{"key":"scene","nameZh":"场景类型","nameEn":"Scene Type","type":"slider","default":0,"options":[
					{"labelZh":"现代工作台","labelEn":"Modern Desk","value":"Modern minimalist desk with laptop, coffee cup, and phone showing the app."},
					{"labelZh":"咖啡厅氛围","labelEn":"Coffee Shop","value":"Cozy coffee shop atmosphere with the phone on a wooden table."},
					{"labelZh":"户外自然","labelEn":"Outdoor Nature","value":"Natural outdoor setting with the phone held against a blurred nature background."}
				]},
				{"key":"mood","nameZh":"情绪色温","nameEn":"Color Mood","type":"slider","default":2,"options":[
					{"labelZh":"冷色","labelEn":"Cool","value":"The scene has cool, clean color tones."},
					{"labelZh":"偏冷","labelEn":"Slightly Cool","value":"The scene leans slightly cool."},
					{"labelZh":"中性","labelEn":"Neutral","value":"Neutral and natural color temperature."},
					{"labelZh":"偏暖","labelEn":"Slightly Warm","value":"The scene leans slightly warm."},
					{"labelZh":"暖色","labelEn":"Warm","value":"The scene has warm, cozy color tones."}
				]}
			]`,
		},
	}
}
