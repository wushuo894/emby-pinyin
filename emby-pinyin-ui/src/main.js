import {createApp} from 'vue'
import {createVuetify} from 'vuetify'
import {aliases, mdi} from 'vuetify/iconsets/mdi'
import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import App from './App.vue'
import './style.css'

const THEME_STORAGE_KEY = 'emby-pinyin-theme'

const resolveInitialTheme = () => {
    try {
        const saved = window.localStorage.getItem(THEME_STORAGE_KEY)
        if (saved === 'light' || saved === 'dark') return saved
    } catch {
        // 忽略存储不可用时的异常，回退到系统偏好。
    }
    return window.matchMedia?.('(prefers-color-scheme: light)').matches ? 'light' : 'dark'
}

const initialTheme = resolveInitialTheme()

// 使用 Vuetify 的 Material Design 图标集，并定义 Emby 风格的浅色与深色双主题。
const vuetify = createVuetify({
    icons: {defaultSet: 'mdi', aliases, sets: {mdi}},
    defaults: {
        VBtn: {
            rounded: 'lg',
            elevation: 0,
        },
        VTextField: {
            variant: 'outlined',
            density: 'comfortable',
            rounded: 'lg',
        },
        VSelect: {
            variant: 'outlined',
            density: 'comfortable',
            rounded: 'lg',
        },
        VCard: {
            elevation: 0,
        },
        VCheckboxBtn: {
            color: 'primary',
        },
        VTooltip: {
            location: 'top',
            openDelay: 250,
        },
    },
    theme: {
        defaultTheme: initialTheme,
        themes: {
            dark: {
                dark: true,
                colors: {
                    background: '#0d1117',
                    surface: '#151b23',
                    'surface-variant': '#1c232d',
                    primary: '#52b54b',
                    'on-primary': '#071a09',
                    secondary: '#8b949e',
                    info: '#58a6ff',
                    success: '#52b54b',
                    warning: '#d29922',
                    error: '#f85149',
                },
            },
            light: {
                dark: false,
                colors: {
                    background: '#f3f5f8',
                    surface: '#ffffff',
                    'surface-variant': '#f7f9fc',
                    primary: '#2e8b3c',
                    'on-primary': '#ffffff',
                    secondary: '#64748b',
                    info: '#2563eb',
                    success: '#2e8b3c',
                    warning: '#d97706',
                    error: '#dc2626',
                },
            },
        },
    },
})

createApp(App).use(vuetify).mount('#app')
