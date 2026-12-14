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
