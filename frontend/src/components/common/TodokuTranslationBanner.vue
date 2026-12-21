<script setup lang="ts">
// todoku v0.2.8：Google翻訳のまま使っている人にだけ、右下に小さく「翻訳を良くする」を出す。
// AIで翻訳している人（Gemini・ChatGPT・Claudeなど、どれでも）には出さない。
import { onMounted, onUnmounted, ref } from 'vue';
import {
  BANNER_SETTING,
  nextBannerState,
  shouldShowTranslationBanner,
} from '@/utils/todokuTranslationSetup';

const props = defineProps<{ paused?: boolean }>();
const emit = defineEmits<{ open: [] }>();

const visible = ref(false);
const state = ref('');

async function check() {
  try {
    const res = await fetch('/api/settings');
    if (!res.ok) return;
    const data = await res.json();
    state.value = data[BANNER_SETTING] || '';
    visible.value = shouldShowTranslationBanner(data);
  } catch {
    visible.value = false;
  }
}

async function later() {
  visible.value = false;
  const next = nextBannerState(state.value);
  state.value = next;
  await fetch('/api/settings', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ [BANNER_SETTING]: next }),
  }).catch(() => undefined);
}

function onChanged() {
  void check();
}

let timer: ReturnType<typeof setTimeout> | undefined;
onMounted(() => {
  // 起動直後の画面（クラブ選びなど）が落ち着いてから出す
  timer = setTimeout(() => void check(), 4000);
  window.addEventListener('translation-settings-changed', onChanged);
});
onUnmounted(() => {
  if (timer) clearTimeout(timer);
  window.removeEventListener('translation-settings-changed', onChanged);
});

defineExpose({ check });
</script>

<template>
  <div
    v-if="visible && !props.paused"
    class="fixed bottom-4 right-4 z-40 w-80 max-w-[calc(100vw-2rem)] rounded-lg border border-border bg-bg-primary p-4 shadow-lg"
    role="status"
    data-test="translation-banner"
  >
    <p class="text-sm font-semibold">翻訳を良くする（無料・5分）</p>
    <p class="mt-1 text-xs leading-relaxed text-text-secondary">
      今はGoogle翻訳で訳しています。GoogleのAI「Gemini」にすると、訳がずっと自然になります。0円で、カードも要りません。
    </p>
    <div class="mt-3 flex items-center justify-end gap-2">
      <button type="button" class="btn-secondary text-xs" data-test="later" @click="later">
        今はしない
      </button>
      <button
        type="button"
        class="rounded bg-accent px-3 py-1.5 text-xs font-medium text-white hover:bg-accent/80"
        data-test="open"
        @click="emit('open')"
      >
        設定する
      </button>
    </div>
  </div>
</template>
