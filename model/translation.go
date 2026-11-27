package model

import (
	"encoding/json"
	"strings"
)

// LangMeta 语种元数据
type LangMeta struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Flag string `json:"flag"`
}

// AllLanguages 系统预置的可选语种
var AllLanguages = []LangMeta{
	{"zh", "中文", "🇨🇳"},
	{"en", "English", "🇬🇧"},
	{"fr", "Français", "🇫🇷"},
	{"de", "Deutsch", "🇩🇪"},
	{"es", "Español", "🇪🇸"},
	{"ru", "Русский", "🇷🇺"},
	{"vi", "Tiếng Việt", "🇻🇳"},
}

// GetLangMeta 根据代码获取语种元数据
func GetLangMeta(code string) *LangMeta {
	for i := range AllLanguages {
		if AllLanguages[i].Code == code {
			return &AllLanguages[i]
		}
	}
	return nil
}

// ParseLanguages 解析 JSON 数组字符串为语种代码列表
func ParseLanguages(raw string) []string {
	if raw == "" {
		return []string{"zh", "en"}
	}
	var codes []string
	if err := json.Unmarshal([]byte(raw), &codes); err != nil {
		return []string{"zh", "en"}
	}
	if len(codes) == 0 {
		return []string{"zh", "en"}
	}
	return codes
}

// GetEnabledLangs 获取用户启用的语种元数据列表
func GetEnabledLangs(userLangsJSON string) []LangMeta {
	codes := ParseLanguages(userLangsJSON)
	var langs []LangMeta
	for _, code := range codes {
		if m := GetLangMeta(code); m != nil {
			langs = append(langs, *m)
		}
	}
	if len(langs) == 0 {
		return []LangMeta{{"zh", "中文", "🇨🇳"}, {"en", "English", "🇬🇧"}}
	}
	return langs
}

// I18nEntry 定义一个翻译条目
type I18nEntry struct {
	Key      string
	FormKey  string // Key 中的 . 替换为 _ 用作表单字段名
	Label    string
	Defaults map[string]string // 各语种默认值
	Group    string
}

// DefaultFor 获取指定语种的默认值，不存在则回退中文
func (e *I18nEntry) DefaultFor(lang string) string {
	if v, ok := e.Defaults[lang]; ok {
		return v
	}
	return e.Defaults["zh"]
}

// I18nGroup 定义翻译分组
type I18nGroup struct {
	Name    string
	Entries []I18nEntry
}

// I18nSchema 所有可翻译的条目（供设置页渲染表单）
var I18nSchema = []I18nGroup{
	{
		Name: "界面按钮",
		Entries: []I18nEntry{
			{Key: "btn.about", Label: "关于按钮", Defaults: map[string]string{"zh": "关于", "en": "About"}},
			{Key: "btn.category", Label: "分类按钮", Defaults: map[string]string{"zh": "分类", "en": "Category"}},
			{Key: "btn.consult", Label: "咨询按钮", Defaults: map[string]string{"zh": "咨询", "en": "Consult"}},
		},
	},
	{
		Name: "弹窗标题",
		Entries: []I18nEntry{
			{Key: "popup.select_category", Label: "分类弹窗标题", Defaults: map[string]string{"zh": "选择分类", "en": "Select Category"}},
			{Key: "popup.all", Label: "全部分类", Defaults: map[string]string{"zh": "全部", "en": "All"}},
			{Key: "popup.about_title", Label: "关于弹窗标题", Defaults: map[string]string{"zh": "关于", "en": "About"}},
		},
	},
	{
		Name: "页面提示",
		Entries: []I18nEntry{
			{Key: "filter.empty", Label: "分类无图片", Defaults: map[string]string{"zh": "该分类暂无图片", "en": "No photos in this category"}},
			{Key: "empty.no_photos", Label: "无图片提示", Defaults: map[string]string{"zh": "暂无图片", "en": "No photos yet"}},
			{Key: "empty.go_upload", Label: "去上传", Defaults: map[string]string{"zh": "去上传", "en": "Upload"}},
			{Key: "zoom.hint", Label: "缩放提示", Defaults: map[string]string{"zh": "双击还原 · 拖拽移动", "en": "Double-tap to reset · Drag to move"}},
			{Key: "scroll.hint", Label: "滚动提示", Defaults: map[string]string{"zh": "上滑查看更多", "en": "Swipe up for more"}},
		},
	},
	{
		Name: "咨询表单",
		Entries: []I18nEntry{
			{Key: "consult.title_prefix", Label: "标题前缀", Defaults: map[string]string{"zh": "咨询 - ", "en": "Consult - "}},
			{Key: "consult.subtitle", Label: "副标题", Defaults: map[string]string{"zh": "留下您的信息，我们将尽快与您联系", "en": "Leave your info and we will get back to you"}},
			{Key: "consult.name", Label: "姓名标签", Defaults: map[string]string{"zh": "姓名", "en": "Name"}},
			{Key: "consult.name_placeholder", Label: "姓名占位符", Defaults: map[string]string{"zh": "请输入您的姓名", "en": "Your name"}},
			{Key: "consult.phone", Label: "电话标签", Defaults: map[string]string{"zh": "电话", "en": "Phone"}},
			{Key: "consult.phone_placeholder", Label: "电话占位符", Defaults: map[string]string{"zh": "请输入您的联系电话", "en": "Your phone number"}},
			{Key: "consult.message", Label: "留言标签", Defaults: map[string]string{"zh": "留言", "en": "Message"}},
			{Key: "consult.message_placeholder", Label: "留言占位符", Defaults: map[string]string{"zh": "请输入您想咨询的内容...", "en": "What would you like to ask..."}},
			{Key: "consult.submit", Label: "提交按钮", Defaults: map[string]string{"zh": "提交咨询", "en": "Submit"}},
			{Key: "consult.success_title", Label: "成功标题", Defaults: map[string]string{"zh": "咨询已提交", "en": "Submitted"}},
			{Key: "consult.success_msg", Label: "成功消息", Defaults: map[string]string{"zh": "感谢您的咨询，我们将尽快与您联系！", "en": "Thank you! We will get back to you soon."}},
			{Key: "consult.close", Label: "关闭按钮", Defaults: map[string]string{"zh": "关闭", "en": "Close"}},
		},
	},
}

func init() {
	for i := range I18nSchema {
		for j := range I18nSchema[i].Entries {
			I18nSchema[i].Entries[j].FormKey = strings.ReplaceAll(I18nSchema[i].Entries[j].Key, ".", "_")
		}
	}
}

// ParseTranslations 解析用户翻译 JSON 字符串
// 存储格式: {"zh": {"key": "value"}, "en": {"key": "value"}}
func ParseTranslations(raw string) map[string]map[string]string {
	if raw == "" {
		return nil
	}
	var m map[string]map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil
	}
	return m
}

// MarshalTranslations 将翻译 map 序列化为 JSON
func MarshalTranslations(m map[string]map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	b, _ := json.Marshal(m)
	return string(b)
}
