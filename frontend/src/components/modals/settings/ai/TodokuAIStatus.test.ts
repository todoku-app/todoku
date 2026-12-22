import { flushPromises, mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import ja from '@/i18n/locales/ja';
import TodokuAIStatus from './TodokuAIStatus.vue';

const profiles = [
  { id: 1, name: 'ChatGPT', model: 'gpt-6-luna', is_default: true },
  { id: 2, name: 'Claude', model: 'claude-haiku-5-5', is_default: false },
];

const BaseSelect = {
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template:
    '<select :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
};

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
      stubs: { BaseSelect, SettingGroup: { template: '<div><slot /></div>' } },
    },
  });
  await flushPromises();
  return w;
}

it('lets you pick the AI for translation right here', async () => {
  const w = await mountWith({ translation_provider: 'ai', ai_translation_profile_id: '1' });
  const select = w.get('[data-test=translation-choice] select');
  expect((select.element as HTMLSelectElement).value).toBe('1');
  expect(select.text()).toContain('Google翻訳（AIを使わない）');
  await select.setValue('2');
  const updated = w.emitted('update:settings')!.at(-1)![0] as any;
  expect(updated).toMatchObject({ translation_provider: 'ai', ai_translation_profile_id: '2' });
});

it('can switch back to Google Translate, and shows Google when not using AI', async () => {
  const w = await mountWith({ translation_provider: 'ai', ai_translation_profile_id: '2' });
  await w.get('[data-test=translation-choice] select').setValue('google');
  expect((w.emitted('update:settings')!.at(-1)![0] as any).translation_provider).toBe('google');

  const g = await mountWith({ translation_provider: 'google', ai_translation_profile_id: '2' });
  expect((g.get('[data-test=translation-choice] select').element as HTMLSelectElement).value).toBe(
    'google'
  );
});
