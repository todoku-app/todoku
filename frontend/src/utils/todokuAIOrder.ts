// todoku v0.3.0：翻訳に使うAIの順番。
// 上から順に使い、1番目がうまく訳せないときは2番目へ、全部だめならGoogle翻訳になる（アプリの裏側）。
// 1番目は「翻訳に使うAI」（ai_translation_profile_id、「コンテンツ」の設定と同じ）。
// AIが1つだけのときは順番を保存しない（これまでと同じ動き）。

export interface OrderSettings {
  translation_provider?: string;
  ai_translation_profile_id?: string;
  todoku_translation_ai_order?: string;
}

interface ProfileLike {
  id: number;
  is_default?: boolean;
}

export function parseOrder(raw: string | undefined): number[] {
  const ids: number[] = [];
  for (const part of (raw || '').split(',')) {
    const id = Number(part.trim());
    if (Number.isInteger(id) && id > 0 && !ids.includes(id)) ids.push(id);
  }
  return ids;
}

// 今の順番（消したAIは除く）。翻訳がGoogle翻訳なら空
export function effectiveOrder(s: OrderSettings, profiles: ProfileLike[]): number[] {
  if (s.translation_provider !== 'ai' || profiles.length === 0) return [];
  const exists = (id: number) => profiles.some((p) => p.id === id);
  const saved = parseOrder(s.todoku_translation_ai_order).filter(exists);
  const selected = Number(s.ai_translation_profile_id);
  const first = exists(selected)
    ? selected
    : (saved[0] ?? (profiles.find((p) => p.is_default) ?? profiles[0]).id);
  return [first, ...saved.filter((id) => id !== first)];
}

// 順番を保存するときの設定
export function settingsForOrder(ids: number[]): OrderSettings {
  if (ids.length === 0) {
    return { translation_provider: 'google', todoku_translation_ai_order: '' };
  }
  return {
    translation_provider: 'ai',
    ai_translation_profile_id: String(ids[0]),
    todoku_translation_ai_order: ids.length >= 2 ? ids.join(',') : '',
  };
}

export function moveInOrder(ids: number[], index: number, delta: -1 | 1): number[] {
  const to = index + delta;
  if (to < 0 || to >= ids.length) return ids;
  const next = [...ids];
  [next[index], next[to]] = [next[to], next[index]];
  return next;
}
