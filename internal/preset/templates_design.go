package preset

import "aicon/internal/database"

// 设计风格类模板: flat, 3d, skeuomorphic, neumorphism, glassmorphism, minimal
func designTemplates() []database.Preset {
	return []database.Preset{
		// ===== flat 扁平 (2 模板) =====
		{NameZh: "扁平标准", NameEn: "Flat Standard", Category: "flat",
			PromptTmpl: "A flat design app icon featuring {subject}. {shadow} {shape} {fill} " +
				"{detail} {color_richness} {mood}",
			Tags: "flat,standard,versatile",
			Params: `[
				{"key":"shadow","nameZh":"阴影风格","nameEn":"Shadow Style","type":"slider","default":0,"options":[
					{"labelZh":"无阴影","labelEn":"No Shadow","value":"The design is perfectly flat with absolutely no shadows."},
					{"labelZh":"微阴影","labelEn":"Subtle Shadow","value":"A barely-visible soft shadow adds gentle depth."},
					{"labelZh":"长阴影","labelEn":"Long Shadow","value":"A stylish long shadow is cast at 45 degrees."},
					{"labelZh":"浮动阴影","labelEn":"Float Shadow","value":"A floating drop shadow gives the icon a raised, elevated feel."}
				]},
				{"key":"shape","nameZh":"形状风格","nameEn":"Shape Style","type":"slider","default":1,"options":[
					{"labelZh":"圆润有机","labelEn":"Organic","value":"Built from smooth, organic, rounded shapes."},
					{"labelZh":"标准几何","labelEn":"Geometric","value":"Built from clean geometric shapes."},
					{"labelZh":"硬边锐角","labelEn":"Sharp Edge","value":"Built from precise, hard-edged angular shapes."}
				]},
				{"key":"fill","nameZh":"填充方式","nameEn":"Fill Mode","type":"select","default":0,"options":[
					{"labelZh":"纯色填充","labelEn":"Solid Fill","value":"Each shape is filled with a solid, flat color."},
					{"labelZh":"渐变填充","labelEn":"Gradient Fill","value":"Shapes use subtle gradient fills for depth."},
					{"labelZh":"图案填充","labelEn":"Pattern Fill","value":"Shapes are filled with simple repeating patterns."}
				]}
			]`,
		},
		{NameZh: "Material Design", NameEn: "Material Design", Category: "flat",
			PromptTmpl: "A Google Material Design style app icon of {subject} with clean geometric forms and bold colors. " +
				"{elevation} {corner_radius} {detail} {color_richness} {mood}",
			Tags: "flat,material,google",
			Params: `[
				{"key":"elevation","nameZh":"海拔层级","nameEn":"Elevation","type":"slider","default":1,"options":[
					{"labelZh":"零层","labelEn":"Zero","value":"The icon sits flat at ground level with no elevation."},
					{"labelZh":"低层","labelEn":"Low","value":"A subtle shadow suggests slight elevation from the surface."},
					{"labelZh":"中层","labelEn":"Medium","value":"Clear layered shadows show distinct material layers."},
					{"labelZh":"高层","labelEn":"High","value":"Deep prominent shadows create strong visual hierarchy between layers."}
				]},
				{"key":"corner_radius","nameZh":"圆角","nameEn":"Corner Radius","type":"slider","default":1,"options":[
					{"labelZh":"小圆角","labelEn":"Small","value":"Elements have small, subtle rounded corners."},
					{"labelZh":"中圆角","labelEn":"Medium","value":"Elements have balanced medium rounded corners."},
					{"labelZh":"全圆","labelEn":"Full","value":"Elements use fully rounded pill and circle shapes."}
				]}
			]`,
		},

		// ===== 3d (3 模板) =====
		{NameZh: "3D 渲染", NameEn: "3D Render", Category: "3d",
			PromptTmpl: "A stunning 3D rendered app icon of {subject}. {surface} {lighting} {material_type} " +
				"{depth} {detail} {color_richness} {mood}",
			Tags: "3d,render,versatile",
			Params: `[
				{"key":"surface","nameZh":"表面质感","nameEn":"Surface","type":"slider","default":2,"options":[
					{"labelZh":"哑光","labelEn":"Matte","value":"The surface has a soft matte finish that absorbs light."},
					{"labelZh":"丝缎","labelEn":"Satin","value":"The surface has a subtle satin sheen."},
					{"labelZh":"半光泽","labelEn":"Semi-Gloss","value":"The surface is smooth and semi-glossy."},
					{"labelZh":"高光泽","labelEn":"Glossy","value":"The surface is polished and glossy, catching bright highlights."},
					{"labelZh":"镜面","labelEn":"Mirror","value":"The surface is mirror-like and ultra-reflective with sharp reflections."}
				]},
				{"key":"lighting","nameZh":"光照风格","nameEn":"Lighting","type":"select","default":0,"options":[
					{"labelZh":"柔和棚灯","labelEn":"Soft Studio","value":"Lit by soft, even studio lighting with gentle shadows."},
					{"labelZh":"戏剧侧光","labelEn":"Dramatic Side","value":"Lit by dramatic directional side light casting deep defined shadows."},
					{"labelZh":"边缘轮廓光","labelEn":"Rim Light","value":"Lit with a cinematic rim light that outlines the form with a bright edge."},
					{"labelZh":"霓虹环境光","labelEn":"Neon Ambient","value":"Bathed in colorful neon ambient light from multiple angles."}
				]},
				{"key":"material_type","nameZh":"材质","nameEn":"Material","type":"select","default":0,"options":[
					{"labelZh":"塑料","labelEn":"Plastic","value":"The object appears to be made of smooth, colorful plastic."},
					{"labelZh":"金属","labelEn":"Metal","value":"The object appears to be forged from polished metal with subtle reflections."},
					{"labelZh":"玻璃","labelEn":"Glass","value":"The object appears to be made of translucent glass with light refraction."},
					{"labelZh":"陶瓷","labelEn":"Ceramic","value":"The object appears to be made of fine glazed ceramic."},
					{"labelZh":"橡胶","labelEn":"Rubber","value":"The object appears to be made of soft, squeezable rubber with a matte texture."}
				]},
				{"key":"depth","nameZh":"立体深度","nameEn":"Depth","type":"slider","default":1,"options":[
					{"labelZh":"浅浮雕","labelEn":"Shallow","value":"With a shallow, bas-relief depth."},
					{"labelZh":"标准","labelEn":"Standard","value":"With natural, balanced three-dimensional depth."},
					{"labelZh":"强纵深","labelEn":"Deep","value":"With exaggerated, dramatic depth and strong perspective."}
				]}
			]`,
		},
		{NameZh: "3D 粘土", NameEn: "3D Clay", Category: "3d",
			PromptTmpl: "A charming 3D clay sculpture app icon of {subject}. {softness} {finish} {clay_style} " +
				"{detail} {color_richness} {mood}",
			Tags: "3d,clay,cute",
			Params: `[
				{"key":"softness","nameZh":"柔软度","nameEn":"Softness","type":"slider","default":1,"options":[
					{"labelZh":"硬朗","labelEn":"Firm","value":"The clay forms are firm and well-defined with crisp edges."},
					{"labelZh":"柔和","labelEn":"Soft","value":"The clay forms are soft and rounded with gentle curves."},
					{"labelZh":"极度柔软","labelEn":"Ultra Soft","value":"The clay forms are extremely soft, pillowy, and squishy like marshmallows."}
				]},
				{"key":"finish","nameZh":"表面处理","nameEn":"Finish","type":"select","default":0,"options":[
					{"labelZh":"哑光粘土","labelEn":"Matte Clay","value":"The surface has a natural matte clay finish."},
					{"labelZh":"上釉","labelEn":"Glazed","value":"The surface is glazed with a smooth, shiny coating."},
					{"labelZh":"半透明","labelEn":"Translucent","value":"The surface has a subtle translucent quality, allowing light to pass through slightly."}
				]},
				{"key":"clay_style","nameZh":"风格","nameEn":"Style","type":"select","default":0,"options":[
					{"labelZh":"卡通粘土","labelEn":"Cartoon","value":"Styled as a fun cartoon claymation character."},
					{"labelZh":"手工粘土","labelEn":"Handmade","value":"Styled with visible fingerprints and handcrafted imperfections."},
					{"labelZh":"精致粘土","labelEn":"Polished","value":"Styled as a refined, professionally sculpted clay figure."}
				]}
			]`,
		},
		{NameZh: "3D 等距", NameEn: "3D Isometric", Category: "3d",
			PromptTmpl: "An isometric 3D app icon of {subject} viewed from a classic isometric angle. {iso_complexity} " +
				"{iso_angle} {detail} {color_richness} {mood}",
			Tags: "3d,isometric,technical",
			Params: `[
				{"key":"iso_complexity","nameZh":"场景复杂度","nameEn":"Complexity","type":"slider","default":0,"options":[
					{"labelZh":"单物体","labelEn":"Single Object","value":"A single clean isometric object."},
					{"labelZh":"小场景","labelEn":"Small Scene","value":"A small isometric scene with a few related elements."},
					{"labelZh":"微缩世界","labelEn":"Diorama","value":"A complex isometric miniature world with many detailed elements."}
				]},
				{"key":"iso_angle","nameZh":"视角","nameEn":"View Angle","type":"select","default":0,"options":[
					{"labelZh":"标准等距","labelEn":"Standard","value":"Viewed from the standard isometric perspective."},
					{"labelZh":"俯视等距","labelEn":"Top-Down","value":"Viewed from a higher overhead isometric angle."},
					{"labelZh":"侧视等距","labelEn":"Side","value":"Viewed from a lower side isometric angle."}
				]}
			]`,
		},

		// ===== skeuomorphic 拟态 =====
		{NameZh: "经典拟物", NameEn: "Skeuomorphic Classic", Category: "skeuomorphic",
			PromptTmpl: "A richly detailed skeuomorphic app icon of {subject}. {texture} {wear} {depth_layers} " +
				"{detail} {color_richness} {mood}",
			Tags: "skeuomorphic,realistic,detailed",
			Params: `[
				{"key":"texture","nameZh":"主材质","nameEn":"Texture","type":"select","default":0,"options":[
					{"labelZh":"拉丝金属","labelEn":"Brushed Metal","value":"With brushed aluminum texture showing fine directional grain."},
					{"labelZh":"皮革","labelEn":"Leather","value":"With rich leather texture showing natural grain, stitching, and subtle creases."},
					{"labelZh":"木纹","labelEn":"Woodgrain","value":"With warm hardwood grain texture showing natural rings and amber tones."},
					{"labelZh":"纸张","labelEn":"Paper","value":"With creamy textured paper showing subtle fiber and gentle creases."},
					{"labelZh":"织物","labelEn":"Fabric","value":"With woven fabric texture showing linen or denim thread patterns."},
					{"labelZh":"石材","labelEn":"Stone","value":"With natural stone texture showing mineral veins and smooth polish."}
				]},
				{"key":"wear","nameZh":"磨损度","nameEn":"Wear","type":"slider","default":0,"options":[
					{"labelZh":"崭新","labelEn":"Pristine","value":"The surface is pristine, brand-new and untouched."},
					{"labelZh":"微旧","labelEn":"Slight Wear","value":"The surface shows subtle signs of gentle use and character."},
					{"labelZh":"复古斑驳","labelEn":"Vintage","value":"The surface is weathered with vintage patina, scratches, and beautiful wear."}
				]},
				{"key":"depth_layers","nameZh":"层次深度","nameEn":"Depth Layers","type":"slider","default":1,"options":[
					{"labelZh":"平面","labelEn":"Flat","value":"Elements are arranged in a single flat layer."},
					{"labelZh":"双层","labelEn":"Double","value":"Elements are stacked in two distinct layers with clear depth."},
					{"labelZh":"多层叠加","labelEn":"Multi-Layer","value":"Multiple layers create rich, complex depth with ambient occlusion."}
				]}
			]`,
		},

		// ===== neumorphism 新拟态 =====
		{NameZh: "新拟态", NameEn: "Neumorphism", Category: "neumorphism",
			PromptTmpl: "A neumorphic app icon of {subject} with soft extruded shapes. {base_tone} {depth_type} " +
				"{shadow_spread} {detail} {color_richness} {mood}",
			Tags: "neumorphism,soft,modern",
			Params: `[
				{"key":"base_tone","nameZh":"底色","nameEn":"Base Tone","type":"select","default":0,"options":[
					{"labelZh":"浅灰白","labelEn":"Light Grey","value":"On a light grey-white background with soft white highlights and grey shadows."},
					{"labelZh":"深灰黑","labelEn":"Dark Grey","value":"On a dark charcoal background with subtle dark highlights and deep shadows."},
					{"labelZh":"彩色基底","labelEn":"Colorful","value":"On a tinted colored background with matching tone highlights and shadows."}
				]},
				{"key":"depth_type","nameZh":"凹凸类型","nameEn":"Depth Type","type":"select","default":0,"options":[
					{"labelZh":"凸起浮出","labelEn":"Raised","value":"The shape is raised and extruded outward from the surface."},
					{"labelZh":"凹陷按压","labelEn":"Pressed","value":"The shape is pressed inward, creating an indented concave form."},
					{"labelZh":"混合浮雕","labelEn":"Mixed","value":"Combines both raised and pressed elements for visual contrast."}
				]},
				{"key":"shadow_spread","nameZh":"阴影扩散","nameEn":"Shadow Spread","type":"slider","default":1,"options":[
					{"labelZh":"紧凑","labelEn":"Tight","value":"With tight, close shadows creating a subtle effect."},
					{"labelZh":"标准","labelEn":"Standard","value":"With balanced shadow spread for clear neumorphic depth."},
					{"labelZh":"弥散","labelEn":"Diffuse","value":"With widely spread, dreamy soft shadows creating a pillowy effect."}
				]}
			]`,
		},

		// ===== glassmorphism 玻璃拟态 =====
		{NameZh: "玻璃拟态", NameEn: "Glassmorphism", Category: "glassmorphism",
			PromptTmpl: "A glassmorphism app icon of {subject} with translucent frosted panels. {blur} {tint} " +
				"{glass_layers} {bg_behind} {detail} {color_richness} {mood}",
			Tags: "glassmorphism,frosted,modern",
			Params: `[
				{"key":"blur","nameZh":"模糊度","nameEn":"Blur Level","type":"slider","default":2,"options":[
					{"labelZh":"透明","labelEn":"Clear","value":"The glass is nearly transparent with minimal blur."},
					{"labelZh":"轻微磨砂","labelEn":"Light Frost","value":"The glass has a light frosted blur effect."},
					{"labelZh":"中度磨砂","labelEn":"Medium Frost","value":"The glass has a clear frosted blur, strongly diffusing the background."},
					{"labelZh":"深度磨砂","labelEn":"Heavy Frost","value":"The glass is deeply frosted, almost opaque with heavy gaussian blur."}
				]},
				{"key":"tint","nameZh":"玻璃色调","nameEn":"Glass Tint","type":"select","default":0,"options":[
					{"labelZh":"无色","labelEn":"Clear","value":"The glass is colorless and neutral."},
					{"labelZh":"蓝调","labelEn":"Blue Tint","value":"The glass has a cool blue-violet tint."},
					{"labelZh":"紫调","labelEn":"Purple Tint","value":"The glass has a rich purple-magenta tint."},
					{"labelZh":"暖调","labelEn":"Warm Tint","value":"The glass has a warm amber-rose tint."}
				]},
				{"key":"glass_layers","nameZh":"层叠数","nameEn":"Layers","type":"slider","default":1,"options":[
					{"labelZh":"单层","labelEn":"Single","value":"A single frosted glass panel."},
					{"labelZh":"双层","labelEn":"Double","value":"Two overlapping glass panels at different depths."},
					{"labelZh":"多层","labelEn":"Multi","value":"Multiple stacked glass panels creating complex translucent depth."}
				]},
				{"key":"bg_behind","nameZh":"背景","nameEn":"Background","type":"select","default":0,"options":[
					{"labelZh":"渐变色","labelEn":"Gradient","value":"Behind the glass, a colorful gradient background glows softly."},
					{"labelZh":"抽象形状","labelEn":"Abstract","value":"Behind the glass, abstract colored shapes float and blur."},
					{"labelZh":"图案纹理","labelEn":"Pattern","value":"Behind the glass, a subtle pattern texture is visible."}
				]}
			]`,
		},

		// ===== minimal 极简 =====
		{NameZh: "极简风格", NameEn: "Minimal Style", Category: "minimal",
			PromptTmpl: "An ultra-minimal app icon of {subject}. {approach} {elements} {whitespace} " +
				"{detail} {color_richness} {mood}",
			Tags: "minimal,clean,simple",
			Params: `[
				{"key":"approach","nameZh":"极简手法","nameEn":"Approach","type":"select","default":0,"options":[
					{"labelZh":"负空间","labelEn":"Negative Space","value":"Cleverly using negative space to define the subject through absence."},
					{"labelZh":"单线勾勒","labelEn":"Monoline","value":"Drawn with a single continuous line of uniform thickness."},
					{"labelZh":"几何符号","labelEn":"Geometric Symbol","value":"Reduced to its most essential geometric symbol form."},
					{"labelZh":"点阵网格","labelEn":"Dot Grid","value":"Composed of precisely placed dots on an invisible grid."},
					{"labelZh":"粗野主义","labelEn":"Brutalist","value":"Raw and bold with heavy stark shapes and no decoration."}
				]},
				{"key":"elements","nameZh":"元素数量","nameEn":"Elements","type":"slider","default":0,"options":[
					{"labelZh":"1-2个","labelEn":"1-2","value":"Using only 1-2 visual elements for extreme reduction."},
					{"labelZh":"3-5个","labelEn":"3-5","value":"Using 3-5 carefully chosen visual elements."},
					{"labelZh":"6+个","labelEn":"6+","value":"Using 6 or more elements while maintaining clean composition."}
				]},
				{"key":"whitespace","nameZh":"留白比例","nameEn":"Whitespace","type":"slider","default":1,"options":[
					{"labelZh":"适度","labelEn":"Moderate","value":"With a moderate amount of breathing room around the subject."},
					{"labelZh":"大面积","labelEn":"Generous","value":"With generous whitespace, the subject floats in open space."},
					{"labelZh":"极端","labelEn":"Extreme","value":"With extreme whitespace, the subject is tiny and surrounded by vast empty space."}
				]}
			]`,
		},
	}
}
