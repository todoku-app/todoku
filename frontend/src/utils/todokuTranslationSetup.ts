// todoku v0.2.8：Google翻訳のまま使っている人に「翻訳を良くする（無料・5分）」を案内する。
// AI（どの会社のものでも）で翻訳している人には出さない。
// 「今はしない」は2回まで。1回目は約2週間後にもう一度だけ出し、2回目で出さなくする。

export const GEMINI_KEY_PAGE = 'https://aistudio.google.com/apikey';
export const GEMINI_PRESET = {
  name: 'Gemini',
  endpoint: 'https://generativelanguage.googleapis.com/v1beta',
  model: 'gemini-3.5-flash-lite',
};
export const BANNER_SETTING = 'todoku_translation_banner';
export const REMIND_AFTER_MS = 14 * 24 * 60 * 60 * 1000;

export interface BannerSettings {
  translation_enabled?: string | boolean;
  translation_provider?: string;
  todoku_translation_banner?: string;
}

export function shouldShowTranslationBanner(s: BannerSettings, now = Date.now()): boolean {
  if (String(s.translation_enabled) === 'false') return false;
  if (s.translation_provider === 'ai') return false;
  const state = s.todoku_translation_banner || '';
  if (state === '') return true;
  if (state.startsWith('later:')) {
    const at = Number(state.slice('later:'.length));
    return Number.isFinite(at) && now - at >= REMIND_AFTER_MS;
  }
  return false; // 'off'
}

// 「今はしない」を押したあとの値
export function nextBannerState(current: string | undefined, now = Date.now()): string {
  return current ? 'off' : `later:${now}`;
}

// 接続テストの失敗を、分かりやすい言葉にする
export function explainSetupError(code: string | undefined): string {
  // Googleは、違うAPIキーを「要求を受け付けない（400）」で返す（provider_rejected_request）
  switch (code) {
    case 'authentication_failed':
    case 'configuration_invalid':
    case 'provider_rejected_request':
      return 'APIキーが正しくないようです。Googleのページでコピーし直して、もう一度貼ってください（途中で切れていないか、前後に余計な文字が入っていないか）。作ったばかりのAPIキーは、使えるまで1分ほどかかることがあります。1分待ってから、もう一度「試す」を押してみてください。';
    case 'rate_limited':
    case 'usage_limit_reached':
      return 'Geminiの無料枠の回数を使い切っているようです。少し時間をおいてから、もう一度試してください（1日分は日本時間の夕方5時ごろに戻ります）。';
    case 'network_error':
    case 'timeout':
    case 'provider_unavailable':
      return 'Googleにつながりませんでした。インターネットにつながっているか確かめて、もう一度試してください。';
    case 'model_or_endpoint_not_found':
      return 'Googleの側で設定が変わったようです。「ほかのAI（ChatGPT・Claudeなど）を使う」から設定するか、todokuを新しい版にしてください。';
    default:
      return 'うまくつながりませんでした。少し時間をおいてもう一度試すか、「ほかのAI（ChatGPT・Claudeなど）を使う」から設定してください。';
  }
}
