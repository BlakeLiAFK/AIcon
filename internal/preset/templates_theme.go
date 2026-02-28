package preset

import "aicon/internal/database"

// 材质/纸艺/文化/复古/科技/自然/奇幻 + 应用场景类模板
func themeTemplates() []database.Preset {
	return []database.Preset{
		// ===== material 材质 =====
		{NameZh: "材质纹理", NameEn: "Material Texture", Category: "material",
			PromptTmpl: "An app icon of {subject} rendered with rich physical material texture. {material_type} " +
				"{polish} {mat_age} {detail} {color_richness} {mood}",
			Tags: "material,texture,realistic",
			Params: `[
				{"key":"material_type","nameZh":"材质类型","nameEn":"Material","type":"select","default":0,"options":[
					{"labelZh":"黄金","labelEn":"Gold","value":"Made of gleaming 24-karat gold with warm reflections."},
					{"labelZh":"白银","labelEn":"Silver","value":"Made of polished sterling silver with cool reflections."},
					{"labelZh":"铜/青铜","labelEn":"Copper/Bronze","value":"Made of warm copper or bronze with reddish-amber tones."},
					{"labelZh":"钻石","labelEn":"Diamond","value":"Made of brilliant-cut diamond with prismatic light refraction."},
					{"labelZh":"大理石","labelEn":"Marble","value":"Made of fine marble with elegant natural veining."},
					{"labelZh":"玉石","labelEn":"Jade","value":"Made of translucent jade with a deep green inner glow."},
					{"labelZh":"冰霜","labelEn":"Ice","value":"Made of crystalline ice with frozen fractures and frost patterns."},
					{"labelZh":"巧克力","labelEn":"Chocolate","value":"Made of rich dark chocolate with a smooth tempered surface."}
				]},
				{"key":"polish","nameZh":"抛光度","nameEn":"Polish","type":"slider","default":1,"options":[
					{"labelZh":"粗糙","labelEn":"Rough","value":"The surface is raw and rough with natural unfinished texture."},
					{"labelZh":"抛光","labelEn":"Polished","value":"The surface is smoothly polished with clear reflections."},
					{"labelZh":"镜面","labelEn":"Mirror","value":"The surface is mirror-polished to a flawless reflective finish."}
				]},
				{"key":"mat_age","nameZh":"氧化老化","nameEn":"Aging","type":"slider","default":0,"options":[
					{"labelZh":"崭新","labelEn":"New","value":"The material is brand new and pristine."},
					{"labelZh":"氧化","labelEn":"Oxidized","value":"The material shows natural oxidation and subtle patina."},
					{"labelZh":"古董级","labelEn":"Antique","value":"The material is heavily aged with deep patina and antique character."}
				]}
			]`,
		},

		// ===== paper 纸艺 =====
		{NameZh: "纸艺风格", NameEn: "Paper Art", Category: "paper",
			PromptTmpl: "A paper craft art app icon of {subject}. {technique} {paper_layers} " +
				"{paper_type} {detail} {color_richness} {mood}",
			Tags: "paper,craft,handmade",
			Params: `[
				{"key":"technique","nameZh":"纸艺技法","nameEn":"Technique","type":"select","default":0,"options":[
					{"labelZh":"剪纸","labelEn":"Paper Cut","value":"Created as layered paper cutout art with crisp cut edges and stacked colored paper."},
					{"labelZh":"衍纸卷","labelEn":"Quilling","value":"Created from tightly rolled paper strips curled into intricate quilling patterns."},
					{"labelZh":"折纸","labelEn":"Origami","value":"Folded from a single sheet of paper in geometric origami style with crisp creases."},
					{"labelZh":"拼贴","labelEn":"Collage","value":"Created as a mixed-media collage from torn magazine pages and newspaper clippings."},
					{"labelZh":"撕纸","labelEn":"Torn Paper","value":"Created from pieces of roughly torn paper with ragged fibrous edges."}
				]},
				{"key":"paper_layers","nameZh":"层数","nameEn":"Layers","type":"slider","default":1,"options":[
					{"labelZh":"单层","labelEn":"Single","value":"A flat single layer of paper."},
					{"labelZh":"2-3层","labelEn":"2-3 Layers","value":"Two to three layers of paper stacked with visible depth between them."},
					{"labelZh":"多层","labelEn":"Multi-Layer","value":"Many layers creating complex three-dimensional paper sculpture depth."}
				]},
				{"key":"paper_type","nameZh":"纸张类型","nameEn":"Paper Type","type":"select","default":0,"options":[
					{"labelZh":"彩纸","labelEn":"Colored Paper","value":"Using bright, solid-colored craft paper."},
					{"labelZh":"牛皮纸","labelEn":"Kraft Paper","value":"Using warm natural brown kraft paper."},
					{"labelZh":"报纸杂志","labelEn":"Newsprint","value":"Using recycled newspaper and magazine pages with visible text fragments."}
				]}
			]`,
		},

		// ===== cultural 文化 =====
		{NameZh: "文化风格", NameEn: "Cultural Style", Category: "cultural",
			PromptTmpl: "A culturally-inspired app icon of {subject}. {culture} {authenticity} " +
				"{ornament_density} {detail} {color_richness} {mood}",
			Tags: "cultural,traditional,heritage",
			Params: `[
				{"key":"culture","nameZh":"文化来源","nameEn":"Culture","type":"select","default":0,"options":[
					{"labelZh":"中国传统","labelEn":"Chinese","value":"In traditional Chinese art style with cloud motifs, red-gold palette, and brush painting aesthetics."},
					{"labelZh":"日本浮世绘","labelEn":"Ukiyo-e","value":"In Japanese ukiyo-e woodblock print style with flat color areas and bold outlines."},
					{"labelZh":"凯尔特编织","labelEn":"Celtic","value":"In Celtic style with interlocking knotwork patterns and endless weaving lines."},
					{"labelZh":"阿兹特克图腾","labelEn":"Aztec","value":"In Aztec style with bold geometric tribal patterns and stepped pyramid motifs."},
					{"labelZh":"伊斯兰几何","labelEn":"Islamic","value":"In Islamic art style with intricate geometric tessellations and arabesque vine patterns."},
					{"labelZh":"非洲部落","labelEn":"African","value":"In African tribal art style with bold patterns, earth tones, and symbolic shapes."},
					{"labelZh":"北欧符文","labelEn":"Nordic Rune","value":"In Norse Viking style with angular rune symbols and carved wood aesthetics."},
					{"labelZh":"古埃及","labelEn":"Egyptian","value":"In ancient Egyptian style with hieroglyphic elements, profile views, and gold-lapis colors."}
				]},
				{"key":"authenticity","nameZh":"传统程度","nameEn":"Authenticity","type":"slider","default":1,"options":[
					{"labelZh":"现代演绎","labelEn":"Modern","value":"A modern contemporary interpretation of the cultural style."},
					{"labelZh":"忠实传统","labelEn":"Traditional","value":"Faithfully following traditional artistic conventions."},
					{"labelZh":"古典复原","labelEn":"Classical","value":"A meticulous classical restoration faithful to historical originals."}
				]},
				{"key":"ornament_density","nameZh":"装饰密度","nameEn":"Ornament Density","type":"slider","default":1,"options":[
					{"labelZh":"简约","labelEn":"Sparse","value":"With minimal, sparse decorative elements."},
					{"labelZh":"适度","labelEn":"Moderate","value":"With a balanced amount of ornamental detail."},
					{"labelZh":"繁复","labelEn":"Dense","value":"With dense, richly layered ornamental patterns covering the surface."}
				]}
			]`,
		},

		// ===== retro 复古 =====
		{NameZh: "复古年代", NameEn: "Retro Vintage", Category: "retro",
			PromptTmpl: "A vintage retro app icon of {subject}. {era} {retro_wear} " +
				"{grain} {detail} {color_richness} {mood}",
			Tags: "retro,vintage,nostalgic",
			Params: `[
				{"key":"era","nameZh":"年代风格","nameEn":"Era","type":"select","default":4,"options":[
					{"labelZh":"Art Deco 20s","labelEn":"Art Deco","value":"In 1920s Art Deco style with geometric symmetry, gold-black palette, and sunburst patterns."},
					{"labelZh":"世纪中叶 50s","labelEn":"Mid-Century","value":"In mid-century modern style with atomic-age starbursts, boomerang shapes, and retro-futuristic optimism."},
					{"labelZh":"迷幻 60s","labelEn":"Psychedelic","value":"In 1960s psychedelic style with swirling rainbow tie-dye colors and kaleidoscopic forms."},
					{"labelZh":"迪斯科 70s","labelEn":"Disco 70s","value":"In 1970s disco style with warm earth tones, geometric patterns, and groovy shapes."},
					{"labelZh":"合成波 80s","labelEn":"Synthwave 80s","value":"In 1980s synthwave style with neon pink-cyan grids, chrome effects, and sunset gradients."},
					{"labelZh":"孟菲斯 90s","labelEn":"Memphis 90s","value":"In 1990s Memphis design style with squiggles, terrazzo, bold primary colors, and playful shapes."},
					{"labelZh":"蒸汽波","labelEn":"Vaporwave","value":"In vaporwave aesthetic with pink-purple gradients, glitch effects, and dreamy pastel tones."},
					{"labelZh":"蒸汽朋克","labelEn":"Steampunk","value":"In steampunk style with brass gears, copper pipes, Victorian mechanical contraptions, and warm sepia."}
				]},
				{"key":"retro_wear","nameZh":"做旧程度","nameEn":"Wear Level","type":"slider","default":1,"options":[
					{"labelZh":"崭新","labelEn":"Fresh","value":"With crisp, clean colors as if freshly printed."},
					{"labelZh":"微旧","labelEn":"Slight Wear","value":"With slight fading and minor wear marks for authenticity."},
					{"labelZh":"严重做旧","labelEn":"Heavy Wear","value":"With heavy distressing, faded colors, creases, and aged paper textures."}
				]},
				{"key":"grain","nameZh":"颗粒噪点","nameEn":"Film Grain","type":"slider","default":1,"options":[
					{"labelZh":"无","labelEn":"None","value":"No film grain, clean image."},
					{"labelZh":"轻微","labelEn":"Light Grain","value":"With light film grain adding subtle vintage texture."},
					{"labelZh":"浓重","labelEn":"Heavy Grain","value":"With heavy, visible grain and noise like aged film stock."}
				]}
			]`,
		},

		// ===== tech 科技 =====
		{NameZh: "科技风格", NameEn: "Tech Style", Category: "tech",
			PromptTmpl: "A technology-inspired app icon of {subject}. {tech_sub_style} {tech_glow} " +
				"{tech_color} {detail} {color_richness} {mood}",
			Tags: "tech,digital,futuristic",
			Params: `[
				{"key":"tech_sub_style","nameZh":"科技类型","nameEn":"Tech Type","type":"select","default":0,"options":[
					{"labelZh":"几何芯片","labelEn":"Chip Geometric","value":"Constructed from precise geometric shapes like hexagons, circuits, and crystalline facets."},
					{"labelZh":"电路板","labelEn":"Circuit Board","value":"Designed as a PCB circuit board with traces, solder points, and electronic components."},
					{"labelZh":"全息投影","labelEn":"Hologram","value":"Rendered as a translucent holographic projection with scan lines and blue light."},
					{"labelZh":"线框网格","labelEn":"Wireframe","value":"Displayed as a 3D wireframe mesh with visible polygon edges and grid structure."},
					{"labelZh":"数据粒子","labelEn":"Data Particles","value":"Formed from thousands of tiny floating data particles and glowing nodes."}
				]},
				{"key":"tech_glow","nameZh":"科技光效","nameEn":"Tech Glow","type":"slider","default":1,"options":[
					{"labelZh":"微光","labelEn":"Subtle","value":"With subtle, understated technological luminance."},
					{"labelZh":"标准","labelEn":"Standard","value":"With clear, visible tech glow effects."},
					{"labelZh":"强烈","labelEn":"Intense","value":"With intense, brilliant tech lighting and lens flare effects."}
				]},
				{"key":"tech_color","nameZh":"配色","nameEn":"Color Scheme","type":"select","default":0,"options":[
					{"labelZh":"冷蓝银","labelEn":"Cool Blue","value":"In a cool palette of electric blue, silver, and white."},
					{"labelZh":"紫色赛博","labelEn":"Cyber Purple","value":"In cyberpunk purple, magenta, and deep violet tones."},
					{"labelZh":"绿色矩阵","labelEn":"Matrix Green","value":"In Matrix-inspired green phosphor on black."},
					{"labelZh":"全息彩虹","labelEn":"Holo Rainbow","value":"In shifting holographic rainbow iridescent colors."}
				]}
			]`,
		},

		// ===== nature 自然 =====
		{NameZh: "自然风格", NameEn: "Nature Style", Category: "nature",
			PromptTmpl: "A nature-inspired app icon of {subject}. {biome} {nat_season} " +
				"{organic_density} {detail} {color_richness} {mood}",
			Tags: "nature,organic,botanical",
			Params: `[
				{"key":"biome","nameZh":"自然生态","nameEn":"Biome","type":"select","default":0,"options":[
					{"labelZh":"花卉植物","labelEn":"Floral","value":"Surrounded by delicate flowers, petals, and botanical leaves."},
					{"labelZh":"热带雨林","labelEn":"Tropical","value":"Surrounded by lush tropical palm fronds, monstera leaves, and exotic plants."},
					{"labelZh":"温带森林","labelEn":"Forest","value":"Surrounded by woodland elements: oak leaves, mushrooms, and ferns."},
					{"labelZh":"海洋珊瑚","labelEn":"Ocean","value":"Surrounded by ocean elements: coral, seashells, bubbles, and flowing seaweed."},
					{"labelZh":"山脉雪峰","labelEn":"Mountain","value":"Set against mountain peaks, snow caps, and alpine elements."},
					{"labelZh":"沙漠戈壁","labelEn":"Desert","value":"Surrounded by desert elements: cacti, sand dunes, and warm stone."}
				]},
				{"key":"nat_season","nameZh":"季节","nameEn":"Season","type":"select","default":0,"options":[
					{"labelZh":"春","labelEn":"Spring","value":"In spring atmosphere with fresh green buds and cherry blossoms."},
					{"labelZh":"夏","labelEn":"Summer","value":"In summer atmosphere with bright sunshine and vibrant lush greens."},
					{"labelZh":"秋","labelEn":"Autumn","value":"In autumn atmosphere with golden-red falling leaves and warm tones."},
					{"labelZh":"冬","labelEn":"Winter","value":"In winter atmosphere with frost, snow crystals, and bare elegant branches."}
				]},
				{"key":"organic_density","nameZh":"自然元素密度","nameEn":"Element Density","type":"slider","default":1,"options":[
					{"labelZh":"点缀","labelEn":"Accent","value":"With a few subtle natural elements as delicate accents."},
					{"labelZh":"环绕","labelEn":"Surround","value":"With natural elements surrounding and framing the subject."},
					{"labelZh":"密布","labelEn":"Dense","value":"With dense, lush natural elements filling the entire composition."}
				]}
			]`,
		},

		// ===== fantasy 奇幻 =====
		{NameZh: "奇幻风格", NameEn: "Fantasy Style", Category: "fantasy",
			PromptTmpl: "A fantasy-themed app icon of {subject}. {sub_genre} {magic_intensity} " +
				"{fantasy_era} {detail} {color_richness} {mood}",
			Tags: "fantasy,magical,mythical",
			Params: `[
				{"key":"sub_genre","nameZh":"奇幻子类","nameEn":"Sub Genre","type":"select","default":0,"options":[
					{"labelZh":"魔法光效","labelEn":"Magic Sparkle","value":"Surrounded by magical sparkles, glowing runes, and starlight particles."},
					{"labelZh":"暗黑哥特","labelEn":"Dark Gothic","value":"In dark gothic fantasy style with thorns, ravens, and ominous purple-black tones."},
					{"labelZh":"精灵仙境","labelEn":"Fairy Realm","value":"In ethereal fairy realm style with translucent wings, dewdrops, and soft magical light."},
					{"labelZh":"炼金术","labelEn":"Alchemy","value":"In alchemical style with bubbling potions, mysterious symbols, and arcane apparatus."},
					{"labelZh":"符文魔法阵","labelEn":"Rune Circle","value":"Enclosed in a glowing magical rune circle with ancient inscriptions."},
					{"labelZh":"天界神圣","labelEn":"Celestial Divine","value":"In celestial divine style with golden halos, angelic light, and heavenly radiance."}
				]},
				{"key":"magic_intensity","nameZh":"魔法强度","nameEn":"Magic Level","type":"slider","default":1,"options":[
					{"labelZh":"微妙","labelEn":"Subtle","value":"With subtle hints of magic barely visible."},
					{"labelZh":"明显","labelEn":"Visible","value":"With clearly visible magical effects and enchantments."},
					{"labelZh":"强烈","labelEn":"Intense","value":"With intense, spectacular magical effects and dazzling enchantments."}
				]},
				{"key":"fantasy_era","nameZh":"时代","nameEn":"Era","type":"select","default":1,"options":[
					{"labelZh":"古代神话","labelEn":"Ancient Myth","value":"Set in an ancient mythological era with primal elemental power."},
					{"labelZh":"中世纪","labelEn":"Medieval","value":"Set in a medieval fantasy world with swords, castles, and dragons."},
					{"labelZh":"现代奇幻","labelEn":"Modern Fantasy","value":"Set in a modern urban fantasy world where magic meets technology."}
				]}
			]`,
		},

		// ===== logo 标志 =====
		{NameZh: "标志风格", NameEn: "Logo Style", Category: "logo",
			PromptTmpl: "A professional logo-style app icon of {subject}. {logo_type} {symmetry} " +
				"{logo_weight} {detail} {color_richness} {mood}",
			Tags: "logo,brand,professional",
			Params: `[
				{"key":"logo_type","nameZh":"标志类型","nameEn":"Logo Type","type":"select","default":0,"options":[
					{"labelZh":"圆形徽章","labelEn":"Circle Badge","value":"Enclosed in a clean circular badge with balanced composition."},
					{"labelZh":"盾形纹章","labelEn":"Shield Emblem","value":"Placed on a heraldic shield with a prestigious emblem design."},
					{"labelZh":"印章图章","labelEn":"Stamp Seal","value":"Designed as a rubber stamp or wax seal with distressed edges."},
					{"labelZh":"负空间","labelEn":"Negative Space","value":"Cleverly using negative space to reveal the subject within a geometric shape."},
					{"labelZh":"渐变现代","labelEn":"Modern Gradient","value":"A sleek modern logo with smooth gradient fills and clean geometry."}
				]},
				{"key":"symmetry","nameZh":"对称性","nameEn":"Symmetry","type":"select","default":0,"options":[
					{"labelZh":"完全对称","labelEn":"Symmetric","value":"With perfect bilateral or radial symmetry."},
					{"labelZh":"近似对称","labelEn":"Near Symmetric","value":"With approximate symmetry and subtle asymmetric accents."},
					{"labelZh":"自由构图","labelEn":"Free Form","value":"With free-form asymmetric composition."}
				]},
				{"key":"logo_weight","nameZh":"视觉重量","nameEn":"Visual Weight","type":"slider","default":1,"options":[
					{"labelZh":"轻盈","labelEn":"Light","value":"With a light, airy visual weight using thin lines and open space."},
					{"labelZh":"均衡","labelEn":"Balanced","value":"With balanced visual weight between positive and negative space."},
					{"labelZh":"厚重","labelEn":"Heavy","value":"With a bold, heavy visual weight using thick forms and solid fills."}
				]}
			]`,
		},

		// ===== emoji 表情 =====
		{NameZh: "表情风格", NameEn: "Emoji Style", Category: "emoji",
			PromptTmpl: "An emoji-style app icon of {subject}. {platform} {emotion} " +
				"{exaggeration} {detail} {color_richness} {mood}",
			Tags: "emoji,expressive,fun",
			Params: `[
				{"key":"platform","nameZh":"平台风格","nameEn":"Platform","type":"select","default":0,"options":[
					{"labelZh":"Apple 3D","labelEn":"Apple 3D","value":"In Apple iOS emoji style with glossy 3D rendering and warm lighting."},
					{"labelZh":"Google Noto","labelEn":"Google Noto","value":"In Google Noto emoji style with flat, friendly, blob-like shapes."},
					{"labelZh":"Microsoft Fluent","labelEn":"MS Fluent","value":"In Microsoft Fluent 3D emoji style with playful depth and vivid colors."},
					{"labelZh":"像素风","labelEn":"Pixel","value":"As a pixelated retro-style emoji with chunky visible pixels."}
				]},
				{"key":"emotion","nameZh":"情感","nameEn":"Emotion","type":"select","default":0,"options":[
					{"labelZh":"开心","labelEn":"Happy","value":"Expressing pure joy and happiness with a big warm smile."},
					{"labelZh":"惊讶","labelEn":"Surprised","value":"Expressing surprise with wide open eyes and an O-shaped mouth."},
					{"labelZh":"酷炫","labelEn":"Cool","value":"Looking cool and confident, perhaps wearing sunglasses."},
					{"labelZh":"调皮","labelEn":"Playful","value":"With a mischievous, tongue-out playful expression."}
				]},
				{"key":"exaggeration","nameZh":"夸张程度","nameEn":"Exaggeration","type":"slider","default":1,"options":[
					{"labelZh":"微妙","labelEn":"Subtle","value":"With subtle, restrained facial features."},
					{"labelZh":"正常","labelEn":"Normal","value":"With standard emoji-level expression."},
					{"labelZh":"极度夸张","labelEn":"Extreme","value":"With wildly exaggerated, over-the-top features and expressions."}
				]}
			]`,
		},

		// ===== game 游戏 =====
		{NameZh: "游戏风格", NameEn: "Game Style", Category: "game",
			PromptTmpl: "A game-inspired app icon of {subject}. {genre} {rarity} " +
				"{game_wear} {detail} {color_richness} {mood}",
			Tags: "game,interactive,playful",
			Params: `[
				{"key":"genre","nameZh":"游戏类型","nameEn":"Genre","type":"select","default":0,"options":[
					{"labelZh":"RPG 奇幻","labelEn":"RPG Fantasy","value":"In RPG fantasy game style with magical glow, ornate borders, and medieval aesthetics."},
					{"labelZh":"休闲益智","labelEn":"Casual Puzzle","value":"In casual mobile game style with bright candy colors and rounded bubbly shapes."},
					{"labelZh":"策略战棋","labelEn":"Strategy","value":"In strategy game style with a tactical military map aesthetic and precise details."},
					{"labelZh":"街机经典","labelEn":"Arcade Classic","value":"In classic arcade game style with bold pixel-like shapes and retro energy."},
					{"labelZh":"太空科幻","labelEn":"Sci-Fi Space","value":"In sci-fi space game style with starfields, sleek spacecraft shapes, and cosmic glow."},
					{"labelZh":"恐怖生存","labelEn":"Horror Survival","value":"In horror game style with dark shadows, eerie atmosphere, and blood-red accents."}
				]},
				{"key":"rarity","nameZh":"稀有度","nameEn":"Rarity","type":"slider","default":1,"options":[
					{"labelZh":"普通(灰)","labelEn":"Common","value":"With a common item appearance: simple, clean, grey-bordered frame."},
					{"labelZh":"稀有(蓝)","labelEn":"Rare","value":"With a rare item appearance: blue glowing border and enhanced detail."},
					{"labelZh":"史诗(紫)","labelEn":"Epic","value":"With an epic item appearance: purple glowing aura and ornate embellishments."},
					{"labelZh":"传说(金)","labelEn":"Legendary","value":"With a legendary item appearance: golden radiant glow, sparkles, and maximum embellishment."}
				]},
				{"key":"game_wear","nameZh":"使用痕迹","nameEn":"Battle Wear","type":"slider","default":0,"options":[
					{"labelZh":"崭新","labelEn":"Pristine","value":"Brand new and unused, in perfect condition."},
					{"labelZh":"战斗过","labelEn":"Battle-worn","value":"Showing signs of battle with minor scratches and scuff marks."},
					{"labelZh":"古老残破","labelEn":"Ancient","value":"Ancient and weathered with cracks, rust, and centuries of wear."}
				]}
			]`,
		},

		// ===== food 美食 =====
		{NameZh: "美食风格", NameEn: "Food Style", Category: "food",
			PromptTmpl: "A food-themed app icon of {subject}. {render_style} {freshness} " +
				"{garnish} {detail} {color_richness} {mood}",
			Tags: "food,delicious,appetizing",
			Params: `[
				{"key":"render_style","nameZh":"渲染风格","nameEn":"Render Style","type":"select","default":0,"options":[
					{"labelZh":"照片级写实","labelEn":"Photorealistic","value":"Rendered in photorealistic style with studio food photography lighting."},
					{"labelZh":"卡通可爱","labelEn":"Kawaii Cartoon","value":"Rendered as a cute kawaii cartoon with a smiling face and rosy cheeks."},
					{"labelZh":"扁平简约","labelEn":"Flat Simple","value":"Rendered in clean flat design with simple shapes and solid colors."},
					{"labelZh":"水彩手绘","labelEn":"Watercolor","value":"Rendered as a delicate watercolor food illustration."}
				]},
				{"key":"freshness","nameZh":"诱人度","nameEn":"Appeal","type":"slider","default":1,"options":[
					{"labelZh":"平常","labelEn":"Ordinary","value":"Looking ordinary and everyday."},
					{"labelZh":"新鲜诱人","labelEn":"Fresh","value":"Looking fresh, appetizing, and inviting."},
					{"labelZh":"极致美味","labelEn":"Gourmet","value":"Looking absolutely irresistible with gourmet presentation and perfect styling."}
				]},
				{"key":"garnish","nameZh":"装饰元素","nameEn":"Garnish","type":"select","default":1,"options":[
					{"labelZh":"无装饰","labelEn":"None","value":"Simple, without extra garnish or decoration."},
					{"labelZh":"简单点缀","labelEn":"Simple","value":"With a simple herb leaf or sauce drizzle garnish."},
					{"labelZh":"丰富搭配","labelEn":"Elaborate","value":"With elaborate plating, multiple garnishes, and artistic food styling."}
				]}
			]`,
		},

		// ===== season 季节 =====
		{NameZh: "季节节日", NameEn: "Season & Holiday", Category: "season",
			PromptTmpl: "A seasonal themed app icon of {subject}. {season_theme} {festivity} " +
				"{elements_style} {detail} {color_richness} {mood}",
			Tags: "season,holiday,festive",
			Params: `[
				{"key":"season_theme","nameZh":"季节/节日","nameEn":"Theme","type":"select","default":0,"options":[
					{"labelZh":"春(樱花)","labelEn":"Spring","value":"In a spring theme with cherry blossoms, fresh green sprouts, and gentle pink petals."},
					{"labelZh":"夏(阳光)","labelEn":"Summer","value":"In a summer theme with bright sunshine, beach vibes, and vibrant tropical colors."},
					{"labelZh":"秋(红叶)","labelEn":"Autumn","value":"In an autumn theme with golden-red maple leaves, harvest gourds, and warm amber tones."},
					{"labelZh":"冬(雪花)","labelEn":"Winter","value":"In a winter theme with snowflakes, frost crystals, and cozy warm accents."},
					{"labelZh":"圣诞","labelEn":"Christmas","value":"In a Christmas theme with red-green colors, candy canes, and golden bells."},
					{"labelZh":"万圣节","labelEn":"Halloween","value":"In a Halloween theme with jack-o-lanterns, bats, dark purple-orange palette."},
					{"labelZh":"情人节","labelEn":"Valentine","value":"In a Valentine's theme with red hearts, pink roses, and romantic soft glow."},
					{"labelZh":"新年","labelEn":"New Year","value":"In a festive New Year theme with fireworks, confetti, and red-gold celebration colors."}
				]},
				{"key":"festivity","nameZh":"节日感","nameEn":"Festivity","type":"slider","default":1,"options":[
					{"labelZh":"含蓄","labelEn":"Subtle","value":"With subtle, understated seasonal hints."},
					{"labelZh":"明显","labelEn":"Clear","value":"With clearly visible seasonal elements and atmosphere."},
					{"labelZh":"浓烈","labelEn":"Intense","value":"With intensely festive, maximalist seasonal decorations everywhere."}
				]},
				{"key":"elements_style","nameZh":"元素风格","nameEn":"Element Style","type":"select","default":0,"options":[
					{"labelZh":"写实","labelEn":"Realistic","value":"Seasonal elements rendered realistically with natural detail."},
					{"labelZh":"卡通","labelEn":"Cartoon","value":"Seasonal elements rendered in a fun cartoon style."},
					{"labelZh":"扁平","labelEn":"Flat","value":"Seasonal elements rendered in clean flat design."}
				]}
			]`,
		},

		// ===== typography 字体 =====
		{NameZh: "字体排版", NameEn: "Typography", Category: "typography",
			PromptTmpl: "A typography-focused app icon featuring the essence of {subject} expressed through lettering. " +
				"{font_style} {treatment} {layout} {detail} {color_richness} {mood}",
			Tags: "typography,text,lettering",
			Params: `[
				{"key":"font_style","nameZh":"字体风格","nameEn":"Font Style","type":"select","default":0,"options":[
					{"labelZh":"衬线经典","labelEn":"Serif Classic","value":"Using elegant serif letterforms with classical Roman proportions."},
					{"labelZh":"无衬线现代","labelEn":"Sans Modern","value":"Using clean geometric sans-serif letterforms with modern simplicity."},
					{"labelZh":"手写体","labelEn":"Handwritten","value":"Using flowing handwritten script with natural pen strokes."},
					{"labelZh":"哥特体","labelEn":"Gothic","value":"Using dramatic blackletter gothic typeface with ornate strokes."},
					{"labelZh":"街头涂鸦","labelEn":"Graffiti","value":"Using bold street graffiti lettering with spray paint texture and tags."}
				]},
				{"key":"treatment","nameZh":"文字处理","nameEn":"Treatment","type":"select","default":0,"options":[
					{"labelZh":"浮雕立体","labelEn":"Embossed 3D","value":"The letters are embossed with 3D depth, highlights, and shadows."},
					{"labelZh":"霓虹发光","labelEn":"Neon Glow","value":"The letters glow like bright neon signs in the dark."},
					{"labelZh":"印刷压印","labelEn":"Letterpress","value":"The letters appear pressed into the surface with debossed texture."}
				]},
				{"key":"layout","nameZh":"排版方式","nameEn":"Layout","type":"select","default":0,"options":[
					{"labelZh":"居中对称","labelEn":"Centered","value":"The text is centered and symmetrically arranged."},
					{"labelZh":"环绕曲线","labelEn":"Curved","value":"The text flows along curved paths and circular arcs."},
					{"labelZh":"破格出血","labelEn":"Edge Bleed","value":"The text extends boldly beyond the edges, cropped dramatically."}
				]}
			]`,
		},

		// ===== photo 摄影 =====
		{NameZh: "摄影风格", NameEn: "Photo Style", Category: "photo",
			PromptTmpl: "A photography-style app icon of {subject}. {photo_style} {bokeh} " +
				"{film} {detail} {color_richness} {mood}",
			Tags: "photo,realistic,cinematic",
			Params: `[
				{"key":"photo_style","nameZh":"摄影类型","nameEn":"Photo Type","type":"select","default":0,"options":[
					{"labelZh":"影棚产品","labelEn":"Studio Product","value":"Shot in professional studio lighting like a product photograph."},
					{"labelZh":"微距特写","labelEn":"Macro Close-up","value":"Shot in extreme macro close-up revealing tiny intricate details."},
					{"labelZh":"电影调色","labelEn":"Cinematic","value":"Shot with cinematic film color grading, anamorphic lens, and dramatic composition."},
					{"labelZh":"拍立得","labelEn":"Polaroid","value":"Shot as a Polaroid instant photo with characteristic warm tones and white border."},
					{"labelZh":"移轴微缩","labelEn":"Tilt-Shift","value":"Shot with tilt-shift lens creating a miniature model effect."}
				]},
				{"key":"bokeh","nameZh":"景深虚化","nameEn":"Depth of Field","type":"slider","default":1,"options":[
					{"labelZh":"全清晰","labelEn":"Deep Focus","value":"Everything is in sharp focus with deep depth of field."},
					{"labelZh":"浅景深","labelEn":"Shallow","value":"The subject is sharp with a pleasantly blurred background bokeh."},
					{"labelZh":"极端虚化","labelEn":"Extreme Bokeh","value":"Only a tiny focal point is sharp, surrounded by dreamy extreme bokeh."}
				]},
				{"key":"film","nameZh":"胶片效果","nameEn":"Film Effect","type":"select","default":0,"options":[
					{"labelZh":"数码","labelEn":"Digital","value":"Clean digital photography with no film effects."},
					{"labelZh":"柯达暖调","labelEn":"Kodak Warm","value":"With warm Kodak Portra film tones and subtle grain."},
					{"labelZh":"富士冷调","labelEn":"Fuji Cool","value":"With cool Fujifilm Pro tones and blue-green shadows."}
				]}
			]`,
		},

		// ===== pattern 图案 =====
		{NameZh: "图案纹样", NameEn: "Pattern Design", Category: "pattern",
			PromptTmpl: "A pattern-based app icon incorporating {subject}. {pattern_type} {density} " +
				"{integration} {detail} {color_richness} {mood}",
			Tags: "pattern,decorative,repeat",
			Params: `[
				{"key":"pattern_type","nameZh":"图案类型","nameEn":"Pattern Type","type":"select","default":0,"options":[
					{"labelZh":"几何重复","labelEn":"Geometric","value":"Using repeating geometric patterns of triangles, hexagons, and diamonds."},
					{"labelZh":"花卉植物","labelEn":"Floral","value":"Using elegant floral patterns with blooming flowers and curving vines."},
					{"labelZh":"民族部落","labelEn":"Tribal Ethnic","value":"Using bold ethnic tribal patterns with symbolic repeating motifs."},
					{"labelZh":"锦缎花纹","labelEn":"Damask","value":"Using ornate damask patterns with luxurious symmetrical flourishes."},
					{"labelZh":"格纹条纹","labelEn":"Plaid Stripe","value":"Using classic plaid or stripe patterns with intersecting lines."}
				]},
				{"key":"density","nameZh":"图案密度","nameEn":"Density","type":"slider","default":1,"options":[
					{"labelZh":"稀疏","labelEn":"Sparse","value":"With widely spaced, sparse pattern elements."},
					{"labelZh":"适中","labelEn":"Medium","value":"With balanced, evenly distributed pattern density."},
					{"labelZh":"密集","labelEn":"Dense","value":"With tightly packed, dense pattern filling every space."}
				]},
				{"key":"integration","nameZh":"融合方式","nameEn":"Integration","type":"select","default":0,"options":[
					{"labelZh":"图案作背景","labelEn":"Background","value":"The pattern serves as a decorative background behind the subject."},
					{"labelZh":"图案构成主体","labelEn":"Form Subject","value":"The pattern itself forms and defines the shape of the subject."},
					{"labelZh":"图案填充剪影","labelEn":"Fill Silhouette","value":"The subject silhouette is filled with the pattern as a clipping mask."}
				]}
			]`,
		},
	}
}
