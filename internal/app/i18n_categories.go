package app

// 分类名称来自在线服务，限定翻译范围以保留新增分类的原名。
var categoryTranslations = map[string][4]string{
	"发现":    {"Discover", "探索", "見つける", "둘러보기"},
	"热榜":    {"Trending", "熱門榜", "ランキング", "인기 순위"},
	"动漫插画":  {"Anime & Art", "動漫插畫", "アニメ・イラスト", "애니·일러스트"},
	"治愈":    {"Relaxing", "療癒", "癒やし", "힐링"},
	"趣味打工人": {"Work Humor", "職場趣味", "お仕事ユーモア", "직장 유머"},
	"科幻未来":  {"Sci-Fi", "科幻未來", "SF・未来", "SF·미래"},
	"美女人像":  {"Portraits", "美女人像", "女性ポートレート", "여성 인물"},
	"萌宠":    {"Cute Pets", "萌寵", "かわいいペット", "귀여운 반려동물"},
	"风光美景":  {"Scenery", "風景", "風景", "풍경"},
	"高级设计":  {"Design", "設計精選", "デザイン", "디자인"},
	"游戏":    {"Gaming", "遊戲", "ゲーム", "게임"},
}

var categoryAliases = map[string]string{
	"热门榜": "热榜", "排行榜": "热榜", "动漫": "动漫插画",
	"趣味职场": "趣味打工人", "科幻": "科幻未来", "人像": "美女人像",
	"宠物": "萌宠", "风景": "风光美景", "设计": "高级设计",
}

func categoryLabel(name string) string {
	index := activeLanguage.Load()
	if index == 0 {
		return name
	}
	key := name
	if alias, ok := categoryAliases[name]; ok {
		key = alias
	}
	if values, ok := categoryTranslations[key]; ok {
		return values[index-1]
	}
	return name
}
