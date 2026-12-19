import DOMPurify from 'dompurify';
import { bilibiliVideoKey, getBilibiliEmbedUrl, isBilibiliUrl } from './bilibili';

const embedHosts = [
  'youtube.com',
  'youtube-nocookie.com',
  'player.vimeo.com',
  'player.bilibili.com',
];

/** Sanitize at the rendering boundary, including content cached by older versions. */
export function sanitizeArticleHTML(html: string | null | undefined, featuredVideo?: string): string {
  if (!html) return '';
  const fragment = DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true, mathMl: true },
    ADD_TAGS: ['iframe'],
    ADD_ATTR: ['sandbox', 'allowfullscreen', 'data-math', 'loading', 'decoding', 'referrerpolicy'],
    FORBID_TAGS: ['noscript', 'template', 'style', 'svg', 'annotation-xml'],
    FORBID_ATTR: ['style', 'srcdoc'],
    ALLOW_DATA_ATTR: false,
    RETURN_DOM_FRAGMENT: true,
  });
  const featuredKey = bilibiliVideoKey(featuredVideo);
  fragment.querySelectorAll('iframe').forEach((frame) => {
    try {
      const url = new URL(frame.getAttribute('src') || '');
      if (
        !['http:', 'https:'].includes(url.protocol) ||
        url.username ||
        url.password ||
        !embedHosts.some((host) => url.hostname === host || url.hostname.endsWith(`.${host}`))
      ) {
        frame.remove();
        return;
      }
      frame.setAttribute('sandbox', 'allow-scripts allow-same-origin allow-presentation');
      frame.setAttribute('allowfullscreen', '');
      if (isBilibiliUrl(url.href)) {
        if (featuredKey && bilibiliVideoKey(url.href) === featuredKey) {
          frame.remove();
          return;
        }
        frame.setAttribute('src', getBilibiliEmbedUrl(url.href));
        frame.setAttribute('allow', "autoplay 'none'");
      }
    } catch {
      frame.remove();
    }
  });
  fragment
    .querySelectorAll('img')
    .forEach((img) => img.setAttribute('referrerpolicy', 'no-referrer'));
  removeReadMoreLinks(fragment);
  removeLoadingNotices(fragment);
  const template = document.createElement('template');
  template.content.append(fragment);
  return template.innerHTML;
}

// todoku v0.2.5：媒体の配信に入っている「続きを読む」（Seguir leyendo・Leer más・Continua a leggere など）を出さない。
// 押すと元の記事に飛ぶだけで、「本文を自動で表示する」（全文取得）と役割が重なり、読者が迷うため（伊藤さん 2026-12-19）。
// リンクの文字が丸ごとこれらの言葉のときだけ消す。文の途中のリンクは消さない。
const readMorePhrases = new Set([
  // 英語
  'read more',
  'continue reading',
  'keep reading',
  'read full article',
  'read the full article',
  'read full story',
  'read the full story',
  // スペイン語
  'seguir leyendo',
  'sigue leyendo',
  'leer más',
  'leer mas',
  'leer el artículo completo',
  'leer artículo completo',
  // イタリア語
  'continua a leggere',
  'leggi tutto',
  'leggi di più',
  'leggi di piu',
  'leggi l’articolo',
  "leggi l'articolo",
  'leggi l’articolo completo',
  "leggi l'articolo completo",
  // ポルトガル語・フランス語・ドイツ語
  'leia mais',
  'continue lendo',
  'ler mais',
  'lire la suite',
  'lire plus',
  'weiterlesen',
  'mehr lesen',
  // 日本語
  '続きを読む',
  'もっと読む',
]);

export function isReadMoreText(text: string): boolean {
  const normalized = text
    .toLowerCase()
    .replace(/\s+/g, ' ')
    .replace(/^[\s[(«»>→…|-]+|[\s\])«»>→…|.:-]+$/gu, '')
    .trim();
  return readMorePhrases.has(normalized);
}

function removeReadMoreLinks(root: DocumentFragment): void {
  root.querySelectorAll('a').forEach((link) => {
    const isMoreLink = link.classList.contains('more-link');
    if (!isMoreLink && !isReadMoreText(link.textContent || '')) return;
    let parent = link.parentElement;
    link.remove();
    // 中身が無くなった段落（<p></p> など）も消す
    while (parent && parent.textContent?.trim() === '' && !parent.querySelector('img,iframe,video,audio')) {
      const next = parent.parentElement;
      parent.remove();
      parent = next;
    }
  });
}

// todoku v0.2.5：同じURLに次の記事を積み上げるページ（Mundo Deportivo など）の「読み込み中」の札と
// コメント欄のボタンを出さない。新しく取る本文はアプリ側で取り除くが、前の版で保存した本文にも残っているため。
const loadingNoticeSelector = '#infinite-loading, .infinite-loading, .c-detail__comments';
const loadingNoticePhrases = new Set([
  'cargando siguiente contenido',
  'cargando más contenido',
  'mostrar comentarios',
  'loading next article',
  'loading next story',
]);

function removeLoadingNotices(root: DocumentFragment): void {
  root.querySelectorAll(loadingNoticeSelector).forEach((el) => el.remove());
  root.querySelectorAll('p, div, span, button').forEach((el) => {
    if (el.children.length > 0) return;
    const text = (el.textContent || '').toLowerCase().replace(/\s+/g, ' ').trim().replace(/[\s.…]+$/u, '');
    if (loadingNoticePhrases.has(text)) el.remove();
  });
}
