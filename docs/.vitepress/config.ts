import { defineConfig } from 'vitepress'

const configuredBase = process.env.VITEPRESS_BASE ?? '/'
const base = configuredBase.endsWith('/') ? configuredBase : `${configuredBase}/`
const siteUrl = 'https://laravel-go-blade.wendelladriel.com'
const description = 'Blade views for Laravel Go'

export default defineConfig({
  title: 'Blade for Laravel Go',
  description,
  base,
  cleanUrls: true,
  // The benchmark cards live in the repository's art/ directory.
  vite: { server: { fs: { allow: ['..'] } } },
  head: [
    ['link', { rel: 'icon', href: `${base}favicon.ico`, sizes: '48x48' }],
    ['link', { rel: 'icon', type: 'image/png', href: `${base}favicon-32x32.png`, sizes: '32x32' }],
    ['link', { rel: 'apple-touch-icon', href: `${base}apple-touch-icon.png` }],
    ['link', { rel: 'preconnect', href: 'https://fonts.googleapis.com' }],
    ['link', { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' }],
    ['link', { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,500;9..144,700;9..144,800&family=IBM+Plex+Sans:wght@400;500;600&family=IBM+Plex+Mono:wght@400;500;600&display=swap' }],
    ['meta', { name: 'theme-color', content: '#e3342f' }],
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:title', content: 'Blade for Laravel Go' }],
    ['meta', { property: 'og:description', content: description }],
    ['meta', { property: 'og:url', content: siteUrl }],
    ['meta', { property: 'og:image', content: `${siteUrl}/og.jpg` }],
    ['meta', { property: 'og:image:width', content: '1200' }],
    ['meta', { property: 'og:image:height', content: '630' }],
    ['meta', { property: 'og:image:alt', content: 'Blade for Laravel Go' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['meta', { name: 'twitter:image', content: `${siteUrl}/og.jpg` }],
    ['meta', { name: 'twitter:title', content: 'Blade for Laravel Go' }],
    ['meta', { name: 'twitter:description', content: description }],
  ],
  markdown: {
    // Blade's {{ }} in inline code isn't a Vue interpolation.
    config(md) {
      const render = md.renderer.rules.code_inline!
      md.renderer.rules.code_inline = (tokens, idx, options, env, self) =>
        render(tokens, idx, options, env, self).replace('<code', '<code v-pre')
    },
    theme: {
      light: 'min-light',
      dark: 'vitesse-dark',
    },
  },
  themeConfig: {
    logo: '/icon.png',
    nav: [
      { text: 'Guide', link: '/getting-started/installation' },
      { text: 'Benchmarks', link: '/reference/performance' },
      { text: 'Go reference', link: 'https://pkg.go.dev/github.com/WendellAdriel/laravel-go-blade' },
    ],
    sidebar: [
      { text: 'Overview', link: '/overview' },
      {
        text: 'Getting Started',
        items: [
          { text: 'Installation', link: '/getting-started/installation' },
          { text: 'Development and Deployment', link: '/getting-started/development' },
          { text: 'Changelog', link: '/getting-started/changelog' },
        ],
      },
      {
        text: 'The Basics',
        items: [
          { text: 'Views and Data', link: '/basics/views' },
          { text: 'Expressions', link: '/basics/expressions' },
          { text: 'Directives', link: '/basics/directives' },
          { text: 'Layouts and Stacks', link: '/basics/layouts' },
          { text: 'Components', link: '/basics/components' },
        ],
      },
      {
        text: 'Digging Deeper',
        items: [
          { text: 'Extending Blade', link: '/digging-deeper/extending' },
          { text: 'Text Views and Mail', link: '/digging-deeper/text-views' },
          { text: 'Mixing with html/template', link: '/digging-deeper/templates' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'Coming from Blade for PHP', link: '/reference/coming-from-php' },
          { text: 'Performance', link: '/reference/performance' },
        ],
      },
    ],
    search: {
      provider: 'local',
    },
    outline: [2, 3],
    socialLinks: [
      { icon: 'github', link: 'https://github.com/WendellAdriel/laravel-go-blade' },
    ],
    editLink: {
      pattern: 'https://github.com/WendellAdriel/laravel-go-blade/edit/main/docs/:path',
      text: 'Edit this page on GitHub',
    },
    footer: {
      message: 'Released under the MIT License.',
      copyright: 'Copyright © Wendell Adriel',
    },
  },
})
