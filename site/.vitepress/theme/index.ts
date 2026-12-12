import DefaultTheme from 'vitepress/theme'
import type { Theme } from 'vitepress'
import { h } from 'vue'
import '@fontsource/plus-jakarta-sans/600.css'
import '@fontsource/plus-jakarta-sans/700.css'
import '@fontsource/plus-jakarta-sans/800.css'
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@fontsource/inter/700.css'
import '@fontsource/jetbrains-mono/400.css'
import '@fontsource/jetbrains-mono/500.css'
import './style.css'

import JsonTree from './components/JsonTree.vue'
import Tabs from './components/Tabs.vue'
import Tab from './components/Tab.vue'
import Playground from './components/Playground.vue'
import QueryBuilder from './components/QueryBuilder.vue'
import HeroDemo from './components/HeroDemo.vue'

export default {
  extends: DefaultTheme,
  Layout() {
    return h(DefaultTheme.Layout, null, { 'home-hero-image': () => h(HeroDemo) })
  },
  enhanceApp({ app }) {
    app.component('JsonTree', JsonTree)
    app.component('Tabs', Tabs)
    app.component('Tab', Tab)
    app.component('Playground', Playground)
    app.component('QueryBuilder', QueryBuilder)
  }
} satisfies Theme
