import {createApp} from 'vue'
import {createVuetify} from 'vuetify'
import {aliases, mdi} from 'vuetify/iconsets/mdi'
import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import App from './App.vue'
import './style.css'

// 使用 Vuetify 的 Material Design 图标集，避免页面继续依赖 Element Plus。
const vuetify = createVuetify({
    icons: {defaultSet: 'mdi', aliases, sets: {mdi}},
    theme: {
        defaultTheme: 'dark',
        themes: {
            dark: {
                dark: true,
                colors: {
                    background: '#101318',
                    surface: '#191e26',
                    'surface-variant': '#242b35',
                    primary: '#7ab8ff',
                    secondary: '#a8b6ca',
                },
            },
        },
    },
})

createApp(App).use(vuetify).mount('#app')
