package preset

import "aicon/internal/database"

// 色彩/光影/绘画/艺术类模板
func artTemplates() []database.Preset {
	return []database.Preset{
		// ===== gradient 渐变 =====
		{NameZh: "渐变风格", NameEn: "Gradient Style", Category: "gradient",
			PromptTmpl: "A gradient-styled app icon of {subject}. {gradient_type} {color_scheme} " +
				"{subject_style} {intensity} {detail} {color_richness} {mood}",
			Tags: "gradient,colorful,modern",
			Params: `[
				{"key":"gradient_type","nameZh":"渐变类型","nameEn":"Gradient Type","type":"select","default":0,"options":[
					{"labelZh":"线性","labelEn":"Linear","value":"A smooth linear gradient flows across the background."},
					{"labelZh":"径向","labelEn":"Radial","value":"A radial gradient radiates outward from the center."},
					{"labelZh":"角度","labelEn":"Angular","value":"An angular conic gradient sweeps around the center."},
					{"labelZh":"网格","labelEn":"Mesh","value":"A complex mesh gradient with multiple color points blending organically."},
					{"labelZh":"极光","labelEn":"Aurora","value":"An aurora-like gradient with flowing, wave-like color bands."}
				]},
				{"key":"color_scheme","nameZh":"色彩方案","nameEn":"Color Scheme","type":"select","default":0,"options":[
					{"labelZh":"日落暖色","labelEn":"Sunset","value":"Transitioning through warm sunset tones of amber, coral, and deep purple."},
					{"labelZh":"海洋冷色","labelEn":"Ocean","value":"Flowing through deep ocean blues, teals, and aquamarine greens."},
					{"labelZh":"极光幻彩","labelEn":"Aurora","value":"Shimmering with northern aurora colors of green, teal, purple, and pink."},
					{"labelZh":"全息彩虹","labelEn":"Holographic","value":"Shifting through a full holographic rainbow spectrum with iridescent shimmer."},
					{"labelZh":"金属光泽","labelEn":"Metallic","value":"With a sleek metallic gradient of chrome silver, steel grey, and gold."},
					{"labelZh":"糖果粉彩","labelEn":"Candy","value":"Blending soft candy pastels of baby pink, lavender, mint, and peach."}
				]},
				{"key":"subject_style","nameZh":"主体样式","nameEn":"Subject Style","type":"select","default":0,"options":[
					{"labelZh":"白色剪影","labelEn":"White Silhouette","value":"The subject is a clean white silhouette floating over the gradient."},
					{"labelZh":"毛玻璃叠层","labelEn":"Glass Layer","value":"The subject is rendered as frosted glass panels over the gradient."},
					{"labelZh":"渐变融入","labelEn":"Blended","value":"The subject itself is colored by the gradient, blending into the background."}
				]},
				{"key":"intensity","nameZh":"渐变强度","nameEn":"Intensity","type":"slider","default":1,"options":[
					{"labelZh":"柔和","labelEn":"Soft","value":"The gradient transitions are gentle and subtle."},
					{"labelZh":"标准","labelEn":"Standard","value":"The gradient has balanced, clearly visible transitions."},
					{"labelZh":"强烈","labelEn":"Intense","value":"The gradient is vivid and high-contrast with bold color shifts."}
				]}
			]`,
		},

		// ===== dark 暗色 =====
		{NameZh: "暗色主题", NameEn: "Dark Theme", Category: "dark",
			PromptTmpl: "A dark-themed app icon of {subject} on a deep dark background. {dark_glow} {darkness} " +
				"{accent} {dark_texture} {detail} {color_richness} {mood}",
			Tags: "dark,moody,elegant",
			Params: `[
				{"key":"dark_glow","nameZh":"发光效果","nameEn":"Glow Effect","type":"select","default":1,"options":[
					{"labelZh":"无发光","labelEn":"No Glow","value":"No glow effects, purely matte and subtle."},
					{"labelZh":"柔和辉光","labelEn":"Soft Glow","value":"A gentle soft glow emanates from the subject."},
					{"labelZh":"霓虹轮廓","labelEn":"Neon Outline","value":"Bright neon tubes trace the subject outline, casting colored light."},
					{"labelZh":"等离子能量","labelEn":"Plasma","value":"Pulsing plasma energy surrounds the subject with electric intensity."},
					{"labelZh":"余烬火焰","labelEn":"Ember","value":"Glowing embers and sparks drift from the subject like dying fire."}
				]},
				{"key":"darkness","nameZh":"暗度","nameEn":"Darkness","type":"slider","default":1,"options":[
					{"labelZh":"深灰","labelEn":"Dark Grey","value":"On a dark charcoal grey background."},
					{"labelZh":"深黑","labelEn":"Deep Black","value":"On a very deep black background."},
					{"labelZh":"OLED 纯黑","labelEn":"OLED Black","value":"On a pure OLED black background with maximum contrast."}
				]},
				{"key":"accent","nameZh":"强调色","nameEn":"Accent Color","type":"select","default":0,"options":[
					{"labelZh":"电光蓝","labelEn":"Electric Blue","value":"Accented with electric blue highlights."},
					{"labelZh":"品红紫","labelEn":"Magenta","value":"Accented with vivid magenta-purple highlights."},
					{"labelZh":"翡翠绿","labelEn":"Emerald","value":"Accented with rich emerald green highlights."},
					{"labelZh":"琥珀金","labelEn":"Amber Gold","value":"Accented with warm amber-gold highlights."},
					{"labelZh":"赤红","labelEn":"Crimson","value":"Accented with bold crimson red highlights."}
				]},
				{"key":"dark_texture","nameZh":"背景纹理","nameEn":"BG Texture","type":"select","default":0,"options":[
					{"labelZh":"纯色","labelEn":"Solid","value":"A clean solid dark background."},
					{"labelZh":"碳纤维","labelEn":"Carbon Fiber","value":"A carbon fiber weave texture on the background."},
					{"labelZh":"星空","labelEn":"Starfield","value":"A subtle starfield twinkles in the deep background."},
					{"labelZh":"噪点颗粒","labelEn":"Noise","value":"A fine film grain noise adds texture to the background."}
				]}
			]`,
		},

		// ===== monochrome 单色 =====
		{NameZh: "单色风格", NameEn: "Monochrome Style", Category: "monochrome",
			PromptTmpl: "A monochrome app icon of {subject}. {hue} {contrast} {mono_technique} " +
				"{detail} {mood}",
			Tags: "monochrome,single-color,elegant",
			Params: `[
				{"key":"hue","nameZh":"色相","nameEn":"Hue","type":"select","default":0,"options":[
					{"labelZh":"纯黑白","labelEn":"Black & White","value":"In pure black and white with no color."},
					{"labelZh":"棕褐复古","labelEn":"Sepia","value":"In warm sepia brown tones like vintage photography."},
					{"labelZh":"青花蓝","labelEn":"Blue Porcelain","value":"In blue-and-white tones like Chinese porcelain."},
					{"labelZh":"终端绿","labelEn":"Terminal Green","value":"In phosphor green on black like a vintage computer terminal."},
					{"labelZh":"中国红","labelEn":"Chinese Red","value":"In shades of rich Chinese red."},
					{"labelZh":"金色","labelEn":"Gold","value":"In luxurious gold tones from pale to deep."}
				]},
				{"key":"contrast","nameZh":"对比度","nameEn":"Contrast","type":"slider","default":1,"options":[
					{"labelZh":"柔和","labelEn":"Soft","value":"With soft, low contrast and gentle tonal gradations."},
					{"labelZh":"标准","labelEn":"Standard","value":"With balanced, standard contrast."},
					{"labelZh":"极端","labelEn":"Extreme","value":"With extreme high contrast, stark blacks against bright whites."}
				]},
				{"key":"mono_technique","nameZh":"表现技法","nameEn":"Technique","type":"select","default":0,"options":[
					{"labelZh":"剪影","labelEn":"Silhouette","value":"Rendered as a bold flat silhouette."},
					{"labelZh":"浮雕","labelEn":"Emboss","value":"Rendered with an embossed relief effect showing subtle depth."},
					{"labelZh":"版画","labelEn":"Woodcut","value":"Rendered in a woodcut print style with carved line textures."}
				]}
			]`,
		},

		// ===== glow 发光 =====
		{NameZh: "发光风格", NameEn: "Glow Style", Category: "glow",
			PromptTmpl: "An app icon of {subject} with stunning glow effects on a dark background. {glow_type} " +
				"{glow_intensity} {glow_color} {detail} {color_richness} {mood}",
			Tags: "glow,luminous,striking",
			Params: `[
				{"key":"glow_type","nameZh":"发光类型","nameEn":"Glow Type","type":"select","default":0,"options":[
					{"labelZh":"柔和辉光","labelEn":"Soft Aura","value":"A soft, ethereal aura of light surrounds the subject."},
					{"labelZh":"霓虹灯管","labelEn":"Neon Sign","value":"Bright neon glass tubes form the subject like a glowing sign."},
					{"labelZh":"等离子能量","labelEn":"Plasma","value":"Crackling plasma energy arcs and pulses around the subject."},
					{"labelZh":"生物荧光","labelEn":"Bioluminescent","value":"A deep-sea bioluminescent glow radiates with organic light patterns."},
					{"labelZh":"火焰余烬","labelEn":"Fire Ember","value":"Glowing hot embers and sparks create a fiery luminous effect."}
				]},
				{"key":"glow_intensity","nameZh":"发光强度","nameEn":"Intensity","type":"slider","default":1,"options":[
					{"labelZh":"微弱","labelEn":"Faint","value":"A faint, barely-visible glow."},
					{"labelZh":"适中","labelEn":"Medium","value":"A clearly visible moderate glow."},
					{"labelZh":"明亮","labelEn":"Bright","value":"A bright, prominent glow that illuminates the surroundings."},
					{"labelZh":"刺眼","labelEn":"Blinding","value":"An intensely bright, almost blinding glow with lens flare effects."}
				]},
				{"key":"glow_color","nameZh":"发光颜色","nameEn":"Glow Color","type":"select","default":2,"options":[
					{"labelZh":"蓝白冷光","labelEn":"Cool White","value":"Glowing with cool blue-white light."},
					{"labelZh":"暖金阳光","labelEn":"Warm Gold","value":"Glowing with warm golden sunlight tones."},
					{"labelZh":"多彩霓虹","labelEn":"Rainbow Neon","value":"Glowing with multiple vivid neon colors."},
					{"labelZh":"幽绿诡异","labelEn":"Eerie Green","value":"Glowing with an eerie supernatural green light."}
				]}
			]`,
		},

		// ===== line 线性 =====
		{NameZh: "线条风格", NameEn: "Line Art", Category: "line",
			PromptTmpl: "A line art app icon of {subject}. {weight} {line_style} {line_fill} " +
				"{line_complexity} {detail} {color_richness} {mood}",
			Tags: "line,outline,versatile",
			Params: `[
				{"key":"weight","nameZh":"线条粗细","nameEn":"Line Weight","type":"slider","default":1,"options":[
					{"labelZh":"极细","labelEn":"Hairline","value":"Drawn with ultra-thin, hairline strokes."},
					{"labelZh":"标准","labelEn":"Medium","value":"Drawn with clean, consistent medium-weight strokes."},
					{"labelZh":"粗","labelEn":"Bold","value":"Drawn with bold, thick strokes that stand out."},
					{"labelZh":"极粗","labelEn":"Extra Bold","value":"Drawn with extra-bold, heavy strokes creating a strong graphic impact."}
				]},
				{"key":"line_style","nameZh":"线条风格","nameEn":"Line Style","type":"select","default":0,"options":[
					{"labelZh":"连续实线","labelEn":"Solid","value":"Using smooth, continuous solid lines."},
					{"labelZh":"虚线点线","labelEn":"Dashed","value":"Using dashed and dotted lines creating a technical stipple effect."},
					{"labelZh":"手绘草图","labelEn":"Sketch","value":"Using rough, hand-sketched wobbly lines with a casual feel."},
					{"labelZh":"蓝图","labelEn":"Blueprint","value":"Using precise technical blueprint-style white lines on blue background."},
					{"labelZh":"书法笔触","labelEn":"Calligraphy","value":"Using flowing calligraphic brush strokes with varying pressure and width."}
				]},
				{"key":"line_fill","nameZh":"填充方式","nameEn":"Fill","type":"select","default":0,"options":[
					{"labelZh":"无填充","labelEn":"No Fill","value":"Pure outline with no fill, only strokes."},
					{"labelZh":"单色填充","labelEn":"Mono Fill","value":"Outlines filled with a single flat color."},
					{"labelZh":"双色填充","labelEn":"Duo Fill","value":"Outlines with a two-tone duotone color fill."},
					{"labelZh":"渐变填充","labelEn":"Gradient Fill","value":"Outlines with a smooth gradient color fill inside."}
				]},
				{"key":"line_complexity","nameZh":"线条密度","nameEn":"Complexity","type":"slider","default":1,"options":[
					{"labelZh":"极简","labelEn":"Minimal","value":"With very few essential lines, extremely simplified."},
					{"labelZh":"适中","labelEn":"Moderate","value":"With a balanced amount of line detail."},
					{"labelZh":"繁密","labelEn":"Dense","value":"With dense, intricate line work and fine details."}
				]}
			]`,
		},

		// ===== handdrawn 手绘 =====
		{NameZh: "手绘艺术", NameEn: "Hand-drawn Art", Category: "handdrawn",
			PromptTmpl: "A hand-drawn artistic app icon of {subject}. {medium} {texture_paper} " +
				"{stroke_energy} {blending} {detail} {color_richness} {mood}",
			Tags: "handdrawn,artistic,organic",
			Params: `[
				{"key":"medium","nameZh":"画材介质","nameEn":"Medium","type":"select","default":0,"options":[
					{"labelZh":"水彩","labelEn":"Watercolor","value":"Painted in translucent watercolor with soft pigment bleeds and wet-on-wet blending."},
					{"labelZh":"铅笔","labelEn":"Pencil","value":"Drawn with graphite pencil showing hatching, cross-hatching, and tonal shading."},
					{"labelZh":"墨水","labelEn":"Ink","value":"Drawn with black ink using bold brush strokes and splatter effects."},
					{"labelZh":"蜡笔","labelEn":"Crayon","value":"Colored with waxy crayons showing textured strokes and childlike charm."},
					{"labelZh":"粉笔","labelEn":"Chalk","value":"Drawn with pastel chalk on a dark surface with powdery soft edges."},
					{"labelZh":"油画","labelEn":"Oil Paint","value":"Painted in thick impasto oil paint with visible textured brush strokes."},
					{"labelZh":"炭笔","labelEn":"Charcoal","value":"Sketched with charcoal showing dramatic dark smudges and rich tonal depth."},
					{"labelZh":"马克笔","labelEn":"Marker","value":"Colored with bold marker pens showing streaky, graphic fills and sharp lines."}
				]},
				{"key":"texture_paper","nameZh":"纸张纹理","nameEn":"Paper Texture","type":"select","default":0,"options":[
					{"labelZh":"光滑白纸","labelEn":"Smooth White","value":"On smooth white paper."},
					{"labelZh":"水彩纸","labelEn":"Watercolor Paper","value":"On textured watercolor paper with visible grain."},
					{"labelZh":"牛皮纸","labelEn":"Kraft Paper","value":"On warm brown kraft paper."},
					{"labelZh":"黑板","labelEn":"Blackboard","value":"On a dark blackboard surface."}
				]},
				{"key":"stroke_energy","nameZh":"笔触力度","nameEn":"Stroke Energy","type":"slider","default":1,"options":[
					{"labelZh":"轻柔","labelEn":"Gentle","value":"With light, delicate, gentle brush strokes."},
					{"labelZh":"自然","labelEn":"Natural","value":"With natural, confident brush strokes."},
					{"labelZh":"粗犷","labelEn":"Bold","value":"With bold, energetic, expressive brush strokes full of movement."}
				]},
				{"key":"blending","nameZh":"混合程度","nameEn":"Blending","type":"slider","default":1,"options":[
					{"labelZh":"清晰边缘","labelEn":"Sharp","value":"Colors have crisp, clearly defined edges."},
					{"labelZh":"自然过渡","labelEn":"Natural","value":"Colors blend naturally at their meeting points."},
					{"labelZh":"大面积晕染","labelEn":"Heavy Blend","value":"Colors bleed heavily into each other creating dreamy, diffused forms."}
				]}
			]`,
		},

		// ===== pixel 像素 =====
		{NameZh: "像素画", NameEn: "Pixel Art", Category: "pixel",
			PromptTmpl: "A pixel art app icon of {subject}. {resolution} {palette} {dither} " +
				"{pixel_perspective} {detail} {color_richness} {mood}",
			Tags: "pixel,retro,nostalgic",
			Params: `[
				{"key":"resolution","nameZh":"像素分辨率","nameEn":"Resolution","type":"slider","default":1,"options":[
					{"labelZh":"8-bit 极粗","labelEn":"8-bit","value":"In extremely low-resolution 8-bit style with large chunky pixels on roughly a 16x16 grid."},
					{"labelZh":"16-bit","labelEn":"16-bit","value":"In retro 16-bit style with medium-sized visible pixels, around a 32x32 grid."},
					{"labelZh":"32-bit 精细","labelEn":"32-bit","value":"In detailed 32-bit pixel art style with small, refined pixels, around a 64x64 grid."},
					{"labelZh":"64-bit 高清","labelEn":"64-bit","value":"In high-resolution 64-bit pixel art style with tiny precise pixels, around a 128x128 grid."}
				]},
				{"key":"palette","nameZh":"调色板","nameEn":"Palette","type":"select","default":1,"options":[
					{"labelZh":"Game Boy 绿","labelEn":"Game Boy","value":"Using the classic Game Boy 4-shade green monochrome palette."},
					{"labelZh":"NES 经典","labelEn":"NES Classic","value":"Using the limited NES-era palette of 12-16 colors."},
					{"labelZh":"SNES 丰富","labelEn":"SNES Rich","value":"Using a rich SNES-era palette of 32-64 colors."},
					{"labelZh":"CGA 复古","labelEn":"CGA Retro","value":"Using the retro CGA 4-color palette of cyan, magenta, white, and black."},
					{"labelZh":"自由配色","labelEn":"Free Palette","value":"Using a freely chosen modern color palette."}
				]},
				{"key":"dither","nameZh":"抖动效果","nameEn":"Dithering","type":"slider","default":0,"options":[
					{"labelZh":"无抖动","labelEn":"None","value":"No dithering, clean solid pixel fills."},
					{"labelZh":"轻微抖动","labelEn":"Light","value":"Light dithering patterns add subtle shading transitions."},
					{"labelZh":"密集抖动","labelEn":"Heavy","value":"Dense dithering creates complex shading gradients between colors."}
				]},
				{"key":"pixel_perspective","nameZh":"视角","nameEn":"Perspective","type":"select","default":0,"options":[
					{"labelZh":"正面平视","labelEn":"Front","value":"Viewed from the front in a flat, face-on perspective."},
					{"labelZh":"等距 45度","labelEn":"Isometric","value":"Viewed from an isometric 45-degree angle showing depth."},
					{"labelZh":"3/4 俯视","labelEn":"3/4 Top-Down","value":"Viewed from a classic 3/4 top-down RPG perspective."}
				]}
			]`,
		},

		// ===== cartoon 卡通 =====
		{NameZh: "卡通风格", NameEn: "Cartoon Style", Category: "cartoon",
			PromptTmpl: "A cartoon app icon of {subject}. {sub_style} {outline} {expression} " +
				"{proportion} {detail} {color_richness} {mood}",
			Tags: "cartoon,fun,character",
			Params: `[
				{"key":"sub_style","nameZh":"卡通类型","nameEn":"Sub Style","type":"select","default":0,"options":[
					{"labelZh":"可爱 Kawaii","labelEn":"Kawaii","value":"In adorable Japanese kawaii style with round shapes, sparkling eyes, and pastel colors."},
					{"labelZh":"美漫 Comic","labelEn":"Comic","value":"In bold American comic book style with halftone dots, action lines, and dynamic energy."},
					{"labelZh":"日系 Anime","labelEn":"Anime","value":"In Japanese anime style with cel-shading, large expressive eyes, and clean coloring."},
					{"labelZh":"Q版 Chibi","labelEn":"Chibi","value":"In super-deformed chibi style with a tiny body, oversized head, and minimal features."},
					{"labelZh":"波普 Pop Art","labelEn":"Pop Art","value":"In Andy Warhol-inspired pop art style with bold colors and Ben-Day dots."},
					{"labelZh":"复古 Retro","labelEn":"Retro","value":"In 1950s rubber-hose cartoon style with bouncy shapes and pie-cut eyes."}
				]},
				{"key":"outline","nameZh":"轮廓线","nameEn":"Outline","type":"slider","default":1,"options":[
					{"labelZh":"无轮廓","labelEn":"No Outline","value":"With no outlines, shapes defined purely by color."},
					{"labelZh":"标准黑线","labelEn":"Standard","value":"With clean standard black outlines."},
					{"labelZh":"粗黑描边","labelEn":"Thick","value":"With bold, extra-thick black outlines for maximum graphic impact."}
				]},
				{"key":"expression","nameZh":"表情情绪","nameEn":"Expression","type":"select","default":0,"options":[
					{"labelZh":"开心微笑","labelEn":"Happy","value":"With a cheerful happy smiling expression."},
					{"labelZh":"呆萌无辜","labelEn":"Cute Innocent","value":"With a cute, innocent, wide-eyed expression."},
					{"labelZh":"酷炫自信","labelEn":"Cool","value":"With a cool, confident, stylish expression."},
					{"labelZh":"搞怪滑稽","labelEn":"Silly","value":"With a goofy, playful, silly expression."}
				]},
				{"key":"proportion","nameZh":"身体比例","nameEn":"Proportion","type":"slider","default":1,"options":[
					{"labelZh":"写实","labelEn":"Realistic","value":"With natural realistic body proportions."},
					{"labelZh":"卡通化","labelEn":"Stylized","value":"With stylized cartoon proportions."},
					{"labelZh":"极端变形","labelEn":"Extreme","value":"With extremely exaggerated deformed proportions."}
				]}
			]`,
		},

		// ===== abstract 抽象 =====
		{NameZh: "抽象艺术", NameEn: "Abstract Art", Category: "abstract",
			PromptTmpl: "An abstract art app icon inspired by {subject}. {movement} {composition} " +
				"{energy} {detail} {color_richness} {mood}",
			Tags: "abstract,artistic,expressive",
			Params: `[
				{"key":"movement","nameZh":"艺术流派","nameEn":"Art Movement","type":"select","default":0,"options":[
					{"labelZh":"几何抽象","labelEn":"Geometric","value":"In geometric abstract style with precise shapes and clean forms."},
					{"labelZh":"流体有机","labelEn":"Fluid Organic","value":"In organic fluid style with flowing, liquid-like forms."},
					{"labelZh":"立体派","labelEn":"Cubist","value":"In Picasso-inspired cubist style with multi-perspective fragmented forms."},
					{"labelZh":"至上主义","labelEn":"Suprematist","value":"In Malevich suprematist style with floating basic shapes on white."},
					{"labelZh":"点彩主义","labelEn":"Pointillist","value":"In pointillist style built from thousands of tiny colored dots."},
					{"labelZh":"分形数学","labelEn":"Fractal","value":"In mathematical fractal style with self-similar recursive patterns."}
				]},
				{"key":"composition","nameZh":"构图方式","nameEn":"Composition","type":"select","default":0,"options":[
					{"labelZh":"对称居中","labelEn":"Centered","value":"With a balanced, symmetrical centered composition."},
					{"labelZh":"动态不对称","labelEn":"Dynamic","value":"With a dynamic asymmetric composition full of visual tension."},
					{"labelZh":"随机分散","labelEn":"Scattered","value":"With randomly scattered elements across the canvas."}
				]},
				{"key":"energy","nameZh":"动态能量","nameEn":"Energy","type":"slider","default":1,"options":[
					{"labelZh":"静谧","labelEn":"Calm","value":"The composition is serene, calm, and meditative."},
					{"labelZh":"动感","labelEn":"Dynamic","value":"The composition has moderate kinetic energy and movement."},
					{"labelZh":"爆发","labelEn":"Explosive","value":"The composition is explosive, chaotic, and full of intense energy."}
				]}
			]`,
		},
	}
}
