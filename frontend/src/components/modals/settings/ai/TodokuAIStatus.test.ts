import { flushPromises, mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import ja from '@/i18n/locales/ja';
import TodokuAIStatus from './TodokuAIStatus.vue';

const profiles = [
  { id: 1, name: 'ChatGPT', model: 'gpt-6-luna', is_default: true },
  { id: 2, name: 'Claude', model: 'claude-haiku-5-5', is_default: false },
  { id: 3, name: 'Gemini', model: 'gemini-3.5-flash-lite', is_default: false },
];

beforeEach(() => {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(JSON.stringify(profiles)))
  );
  (window as any).showToast = vi.fn();
});
afterEach(() => vi.unstubAllGlobals());

async function mountWith(settings: Record<string, unknown>) {
  const w = mount(TodokuAIStatus, {
    props: { settings: settings as any },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'ja', messages: { ja } })],
      stubs: { SettingGroup: { template: '<div><slot /></div>' } },
    },
  });
  await flushPromises();
  return w;
}
const lastUpdate = (w: any) => w.emitted('update:settings')!.at(-1)![0];

it('shows the order with Google Translate fixed at the end', async () => {
  const w = await mountWith({
    translation_provider: 'ai',
    ai_translation_profile_id: '1',
    todoku_translation_ai_order: '1,2',
  });
  const items = w.findAll('[data-test=order-item]').map((i) => i.text());
  expect(items[0]).toContain('ChatGPT');
  expect(items[1]).toContain('Claude');
  expect(w.get('[data-test=order-google]').text()).toContain('Google翻訳');
  expect(w.get('[data-test=add]').text()).toContain('Gemini');
});

it('moves Claude up, which also makes it the translation AI', async () => {
  const w = await mountWith({
    translation_provider: 'ai',
    ai_translation_profile_id: '1',
    todoku_translation_ai_order: '1,2',
  });
  await w.findAll('[data-test=move-up]')[1].trigger('click');
  expect(lastUpdate(w)).toMatchObject({
    translation_provider: 'ai',
    ai_translation_profile_id: '2',
    todoku_translation_ai_order: '2,1',
  });
});

it('adds an unused AI at the end', async () => {
  const w = await mountWith({ translation_provider: 'ai', ai_translation_profile_id: '1' });
  await w.get('[data-test=add]').trigger('click');
  expect(lastUpdate(w)).toMatchObject({ todoku_translation_ai_order: '1,2' });
});

it('removing the last AI goes back to Google Translate', async () => {
  const w = await mountWith({ translation_provider: 'ai', ai_translation_profile_id: '1' });
  await w.get('[data-test=remove]').trigger('click');
  expect(lastUpdate(w)).toMatchObject({
    translation_provider: 'google',
    todoku_translation_ai_order: '',
  });
});
