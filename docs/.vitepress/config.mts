import { defineConfig } from 'vitepress'

// GitHub Pages 部署在 https://xuejike.github.io/mygo-dsl-onevra/ 子路径下
export default defineConfig({
  lang: 'zh-CN',
  title: 'mygo-dsl-onevra',
  description: 'onevra 组件的 mygo-dsl 扩展库：用 .mgv 模板声明式驱动 onevra 桌面 UI',
  base: '/mygo-dsl-onevra/',
  lastUpdated: true,
  cleanUrls: true,

  themeConfig: {
    nav: [
      { text: '指南', link: '/guide/introduction', activeMatch: '/guide/' },
      { text: '组件', link: '/components/', activeMatch: '/components/' },
      { text: 'mygo', link: 'https://github.com/egoist/mygo' },
      { text: 'mygo-dsl', link: 'https://xuejike.github.io/mygo-dsl/' },
      { text: 'onevra', link: 'https://github.com/oneo-me/onevra' },
      { text: 'GitHub', link: 'https://github.com/xuejike/mygo-dsl-onevra' }
    ],

    sidebar: {
      '/guide/': [
        {
          text: '开始',
          items: [
            { text: '简介', link: '/guide/introduction' },
            { text: '快速上手', link: '/guide/getting-started' }
          ]
        },
        {
          text: '使用约定',
          items: [
            { text: '命名空间与 compat', link: '/guide/namespace' },
            { text: '属性、v-model 与事件', link: '/guide/conventions' },
            { text: '槽子节点', link: '/guide/slot-children' }
          ]
        }
      ],
      '/components/': [
        {
          text: '组件',
          items: [
            { text: '总览', link: '/components/' },
            { text: '操作与导航', link: '/components/actions-nav' },
            { text: '文本输入', link: '/components/text-input' },
            { text: '选择与数值', link: '/components/selection' },
            { text: '反馈与浮层', link: '/components/feedback' },
            { text: '布局', link: '/components/layout' },
            { text: '内容', link: '/components/content' }
          ]
        },
        {
          text: '进阶组件',
          items: [
            { text: '设置页', link: '/components/settings' },
            { text: '展示组件', link: '/components/showcase' },
            { text: '数据可视化', link: '/components/datavis' },
            { text: '交互与背景', link: '/components/interactive' }
          ]
        }
      ]
    },

    socialLinks: [
      { icon: 'github', link: 'https://github.com/xuejike/mygo-dsl-onevra' }
    ],

    outline: { label: '本页目录', level: [2, 3] },
    docFooter: { prev: '上一页', next: '下一页' },
    lastUpdatedText: '最后更新',
    returnToTopLabel: '回到顶部',
    sidebarMenuLabel: '菜单',
    darkModeSwitchLabel: '外观',
    lightModeSwitchTitle: '切换到浅色模式',
    darkModeSwitchTitle: '切换到深色模式',

    search: {
      provider: 'local',
      options: {
        translations: {
          button: { buttonText: '搜索文档', buttonAriaLabel: '搜索文档' },
          modal: {
            noResultsText: '无法找到相关结果',
            resetButtonTitle: '清除查询条件',
            footer: { selectText: '选择', navigateText: '切换', closeText: '关闭' }
          }
        }
      }
    },

    footer: {
      message:
        '基于 MIT 许可发布 · 构建于 <a href="https://github.com/egoist/mygo" target="_blank">mygo</a> 与 <a href="https://github.com/oneo-me/onevra" target="_blank">onevra</a> · DSL 由 <a href="https://xuejike.github.io/mygo-dsl/" target="_blank">mygo-dsl</a> 提供',
      copyright: 'Copyright © 2026 xuejike'
    }
  }
})
