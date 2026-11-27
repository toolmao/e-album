/* ============================
   E-album - 多语言翻译引擎
   ============================ */

var I18N = {
    translations: {
        zh: {
            // 相册页按钮
            'btn.about': '关于',
            'btn.category': '分类',
            'btn.consult': '咨询',
            // 分类弹窗
            'popup.select_category': '选择分类',
            'popup.all': '全部',
            // 关于弹窗
            'popup.about_title': '关于',
            // 筛选
            'filter.empty': '该分类暂无图片',
            // 空状态
            'empty.no_photos': '暂无图片',
            'empty.go_upload': '去上传',
            // 缩放
            'zoom.hint': '双击还原 · 拖拽移动',
            // 滚动提示
            'scroll.hint': '上滑查看更多',
            // 咨询表单
            'consult.title_prefix': '咨询 - ',
            'consult.subtitle': '留下您的信息，我们将尽快与您联系',
            'consult.name': '姓名',
            'consult.name_required': '*',
            'consult.name_placeholder': '请输入您的姓名',
            'consult.email': '邮箱',
            'consult.email_required': '*',
            'consult.email_placeholder': '请输入您的邮箱',
            'consult.phone': '电话',
            'consult.phone_placeholder': '请输入您的联系电话',
            'consult.message': '留言',
            'consult.message_placeholder': '请输入您想咨询的内容...',
            'consult.submit': '提交咨询',
            // 咨询成功
            'consult.success_title': '咨询已提交',
            'consult.success_msg': '感谢您的咨询，我们将尽快与您联系！',
            'consult.close': '关闭',
            // 错误
            'error.request_failed': '请求失败',
            'error.retry': '请稍后重试'
        },
        en: {
            'btn.about': 'About',
            'btn.category': 'Category',
            'btn.consult': 'Consult',
            'popup.select_category': 'Select Category',
            'popup.all': 'All',
            'popup.about_title': 'About',
            'filter.empty': 'No photos in this category',
            'empty.no_photos': 'No photos yet',
            'empty.go_upload': 'Upload',
            'zoom.hint': 'Double-tap to reset · Drag to move',
            'scroll.hint': 'Swipe up for more',
            'consult.title_prefix': 'Consult - ',
            'consult.subtitle': 'Leave your info and we will get back to you',
            'consult.name': 'Name',
            'consult.name_required': '*',
            'consult.name_placeholder': 'Your name',
            'consult.email': 'Email',
            'consult.email_required': '*',
            'consult.email_placeholder': 'Your email address',
            'consult.phone': 'Phone',
            'consult.phone_placeholder': 'Your phone number',
            'consult.message': 'Message',
            'consult.message_placeholder': 'What would you like to ask...',
            'consult.submit': 'Submit',
            'consult.success_title': 'Submitted',
            'consult.success_msg': 'Thank you! We will get back to you soon.',
            'consult.close': 'Close',
            'error.request_failed': 'Request failed',
            'error.retry': 'Please try again later'
        }
    },

    _lang: 'zh',
    _langs: ['zh', 'en'],
    _defaultLang: 'zh',

    t: function (key) {
        var lang = this.translations[this._lang];
        return (lang && lang[key]) || (this.translations[this._defaultLang] && this.translations[this._defaultLang][key]) || key;
    },

    getLang: function () {
        return this._lang;
    },

    detect: function () {
        var saved = localStorage.getItem('e-album-lang');
        if (saved && this._langs.indexOf(saved) !== -1) return saved;
        var nav = (navigator.language || navigator.userLanguage || 'zh').toLowerCase();
        for (var i = 0; i < this._langs.length; i++) {
            if (nav.indexOf(this._langs[i]) !== -1) return this._langs[i];
        }
        return this._defaultLang;
    },

    apply: function () {
        var els = document.querySelectorAll('[data-i18n]');
        for (var i = 0; i < els.length; i++) {
            var key = els[i].getAttribute('data-i18n');
            els[i].textContent = this.t(key);
        }
        var phs = document.querySelectorAll('[data-i18n-ph]');
        for (var j = 0; j < phs.length; j++) {
            var phKey = phs[j].getAttribute('data-i18n-ph');
            phs[j].placeholder = this.t(phKey);
        }
        // 内容翻译（图片标题/分类/描述 + 关于）
        this.applyContent();
        document.documentElement.lang = this._lang === this._defaultLang ? 'zh-CN' : this._lang;
        // 更新语言切换按钮文字
        var label = document.getElementById('langLabel');
        if (label) {
            var meta = (typeof LANG_META === 'object' && LANG_META) ? LANG_META[this._lang] : null;
            if (meta) {
                label.textContent = meta.name;
            } else {
                label.textContent = this._lang === this._defaultLang ? '中文' : this._lang.toUpperCase();
            }
        }
    },

    applyContent: function () {
        var fields = document.querySelectorAll('[data-field]');
        var isDefault = this._lang === this._defaultLang;
        for (var i = 0; i < fields.length; i++) {
            var el = fields[i];
            var field = el.getAttribute('data-field');
            var def = el.getAttribute('data-default');
            if (isDefault) {
                el.textContent = def;
                continue;
            }
            // 从自身或父级 slide 读取 data-trans
            var transStr = el.getAttribute('data-trans');
            if (!transStr) {
                var slide = el.closest('.photo-slide');
                if (slide) transStr = slide.getAttribute('data-trans');
            }
            if (!transStr) continue;
            try {
                var trans = JSON.parse(transStr);
                if (trans[this._lang] && trans[this._lang][field]) {
                    el.textContent = trans[this._lang][field];
                } else {
                    el.textContent = def;
                }
            } catch (e) {
                el.textContent = def;
            }
        }
    },

    switchLang: function (lang) {
        if (this._langs.indexOf(lang) === -1) return;
        this._lang = lang;
        localStorage.setItem('e-album-lang', lang);
        this.apply();
        if (typeof window.onLangChange === 'function') window.onLangChange(lang);
    },

    init: function () {
        // 读取用户启用的语种
        if (typeof window.USER_LANGS === 'object' && window.USER_LANGS && window.USER_LANGS.length > 0) {
            this._langs = window.USER_LANGS;
            this._defaultLang = this._langs[0];
        }
        // 合并用户自定义翻译
        if (typeof window.USER_I18N === 'object' && window.USER_I18N) {
            var userI18n = window.USER_I18N;
            for (var lang in userI18n) {
                if (userI18n.hasOwnProperty(lang)) {
                    if (!this.translations[lang]) {
                        this.translations[lang] = {};
                    }
                    var overrides = userI18n[lang];
                    for (var key in overrides) {
                        if (overrides.hasOwnProperty(key)) {
                            this.translations[lang][key] = overrides[key];
                        }
                    }
                }
            }
        }
        this._lang = this.detect();
        this.apply();
    }
};

document.addEventListener('DOMContentLoaded', function () {
    I18N.init();
});
