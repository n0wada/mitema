import { defineConfig } from 'vitepress'

const sidebar = [
  {
    text: 'はじめに',
    items: [
      { text: 'Mitema とは', link: '/ja/guide/intro' },
      { text: '設計思想', link: '/ja/guide/design' },
      { text: 'クイックスタート', link: '/ja/guide/quick-start' },
      { text: '基本的な書き方', link: '/ja/guide/syntax' },
      { text: 'コメントと関係式', link: '/ja/guide/prose' },
    ],
  },
  {
    text: '組み込み演算子',
    items: [
      { text: '演算子一覧', link: '/ja/operators/' },
      { text: '= 同義関係と説明', link: '/ja/operators/synonym' },
      { text: ': 全体と部分', link: '/ja/operators/part' },
      { text: '> 上位語と下位語', link: '/ja/operators/hyponymy' },
      { text: ':> 例示', link: '/ja/operators/example' },
      { text: '&lt;&gt; 反意関係', link: '/ja/operators/opposition' },
      { text: '~ 類似', link: '/ja/operators/similarity' },
      { text: '~> 対応', link: '/ja/operators/mapping' },
      { text: '| 同等下位語', link: '/ja/operators/siblings' },
      { text: '-> 意味連関', link: '/ja/operators/association' },
      { text: '=> 象徴', link: '/ja/operators/symbolization' },
      { text: ':= 述定', link: '/ja/operators/predication' },
      { text: '--> 関係図', link: '/ja/operators/connection' },
      { text: '==> 変化', link: '/ja/operators/change' },
      { text: '+ 組み合わせ', link: '/ja/operators/combination' },
      { text: '- 欠如', link: '/ja/operators/absence' },
    ],
  },
  {
    text: '高度な記述',
    items: [
      { text: '連鎖', link: '/ja/advanced/chains' },
      { text: '否定', link: '/ja/advanced/negation' },
      { text: '強調', link: '/ja/advanced/emphasis' },
      { text: '対応の内訳', link: '/ja/advanced/mapping' },
      { text: 'スキーマ', link: '/ja/advanced/schemas' },
      { text: 'メタデータ', link: '/ja/advanced/metadata' },
    ],
  },
  {
    text: '実践例',
    items: [
      { text: '物語の分析', link: '/ja/examples/story' },
      { text: '概念の整理', link: '/ja/examples/concepts' },
      { text: '類推と比喩', link: '/ja/examples/analogy' },
      { text: 'アイデアの発想', link: '/ja/examples/ideas' },
      { text: 'ハンバーガーショップの新人教育', link: '/ja/examples/burger-shop' },
      { text: '学校演劇の引き継ぎ', link: '/ja/examples/school-play' },
      { text: 'スーパーマーケットの分業', link: '/ja/examples/supermarket' },
    ],
  },
  {
    text: 'リファレンス',
    items: [
      { text: '言語仕様', link: 'https://github.com/n0wada/mitema/blob/main/SPEC.ja.md' },
      { text: 'データモデル', link: 'https://github.com/n0wada/mitema/blob/main/SPEC.ja.md#9-データモデル' },
      { text: 'Parser API', link: 'https://github.com/n0wada/mitema/blob/main/parser/README.md' },
    ],
  },
]

export default defineConfig({
  title: 'Mitema',
  base: '/mitema/',
  description: '概念どうしの関係を短いテキストで書き表す言語',
  locales: {
    root: {
      label: '日本語',
      lang: 'ja',
      themeConfig: {
        nav: [
          { text: 'ガイド', link: '/ja/' },
          { text: '演算子一覧', link: '/ja/operators/' },
          { text: '実践例', link: '/ja/examples/story' },
        ],
        sidebar: { '/ja/': sidebar },
        outline: { label: 'このページの内容' },
        docFooter: { prev: '前へ', next: '次へ' },
      },
    },
    en: {
      label: 'English',
      lang: 'en',
      description: 'A language for describing relationships between concepts',
    },
  },
  themeConfig: {
    i18nRouting: false,
    logo: '/mitema.png',
    search: { provider: 'local' },
    socialLinks: [{ icon: 'github', link: 'https://github.com/n0wada/mitema' }],
  },
})
