import { afterEach, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';
import { Call } from '@wailsio/runtime';
import { useAppStore } from './app';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { updateRequestHeaders } from '@/utils/updateAuthorization';

vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'en' } }) }));
// Exercise the legacy automatic-install branch; the normal settings UI only checks for updates.
vi.mock('@/composables/core/useSettings', () => ({
  useSettings: () => ({ settings: { value: { auto_update: true } } }),
}));
vi.mock('@wailsio/runtime', () => ({ Call: { ByName: vi.fn(async () => 'desktop-test-token') } }));
afterEach(() => {
  mobileControls.value = false;
  vi.useRealTimers();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

it('skips the desktop update service after a mobile refresh', async () => {
  setActivePinia(createPinia());
  mobileControls.value = true;
  const fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
  await useAppStore().checkForAppUpdates();
  expect(fetchMock).not.toHaveBeenCalled();
});

// todoku: 取得のあとに黙って取ってきて入れ替えることはしない（auto_update が true でも）。
// 入れ替えは「アップデートがあります」の画面で、本人が「今すぐアップデート」を押したときだけ
it('never downloads or installs in the background', async () => {
  setActivePinia(createPinia());
  const fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
  await useAppStore().checkForAppUpdates();
  expect(fetchMock).not.toHaveBeenCalled();
  expect(Call.ByName).not.toHaveBeenCalled();
});

it('authorizes the user-started update through the native capability', async () => {
  expect(await updateRequestHeaders()).toEqual({
    'Content-Type': 'application/json',
    Authorization: 'Bearer desktop-test-token',
  });
});
