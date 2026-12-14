// todoku 独自の設定（カルチョイズム版）
import { copyToClipboard } from '@/utils/clipboard';
import { openInBrowser } from '@/utils/browser';

// 「この記事について話す」で開く掲示板。
// TODO: noteメンバーシップの掲示板のURLが決まったら差し替える（今は伊藤のnoteのトップ）
export const TODOKU_BOARD_URL = 'https://note.com/calcismo';

// 記事のURLをコピーしてから掲示板を開く。読者は掲示板に貼り付けるだけでよい
export async function talkAboutArticle(articleUrl: string): Promise<boolean> {
  const copied = articleUrl ? await copyToClipboard(articleUrl) : false;
  await openInBrowser(TODOKU_BOARD_URL);
  return copied;
}

// Xの投稿画面を開く（日本語の見出しと記事のURL）
export function xShareUrl(title: string, articleUrl: string): string {
  const params = new URLSearchParams({ text: title, url: articleUrl });
  return `https://x.com/intent/post?${params.toString()}`;
}

// LINEの「LINEで送る」画面を開く（LINE公式の共有URL。パソコンのブラウザでも使える）
export function lineShareUrl(title: string, articleUrl: string): string {
  const params = new URLSearchParams({ url: articleUrl, text: title });
  return `https://social-plugins.line.me/lineit/share?${params.toString()}`;
}

export async function shareArticle(
  to: 'x' | 'line',
  article: { title: string; translated_title?: string; url: string }
): Promise<void> {
  const title = article.translated_title || article.title;
  await openInBrowser(to === 'x' ? xShareUrl(title, article.url) : lineShareUrl(title, article.url));
}
