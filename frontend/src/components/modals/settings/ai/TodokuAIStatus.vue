<script setup lang="ts">
// todoku: 設定の「AI」の上に、翻訳に今どのAIを使っているかを平易な1行で出す。
// 本家の「AIの使用量（トークン数）」は、分かりにくいので出さない（AITab から外した）。
// AIを初めて追加したときに翻訳がGoogle翻訳のままなら、そのAIで翻訳するように切り替える。
import { computed, onMounted, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhTranslate } from '@phosphor-icons/vue';
import { SettingGroup } from '@/components/settings';
import { useAIProfiles } from '@/composables/ai/useAIProfiles';
import type { SettingsData } from '@/types/settings';
import type { AIProfile } from '@/types/aiProfile';
import { PhArrowDown, PhArrowUp } from '@phosphor-icons/vue';
import { effectiveOrder, moveInOrder, settingsForOrder } from '@/utils/todokuAIOrder';

const props = defineProps<{ settings: SettingsData }>();
const emit = defineEmits<{ 'update:settings': [settings: SettingsData] }>();
const { t } = useI18n();
const { profiles, fetchProfiles } = useAIProfiles();

const usingAI = computed(() => props.settings.translation_provider === 'ai');
const translationProfile = computed<AIProfile | undefined>(() => {
  if (!usingAI.value) return undefined;
  const id = props.settings.ai_translation_profile_id;
  return (
    profiles.value.find((p) => String(p.id) === id) ??
    profiles.value.find((p) => p.is_default) ??
    profiles.value[0]
  );
});
const suggested = computed(() => profiles.value.find((p) => p.is_default) ?? profiles.value[0]);

// todoku v0.3.0：翻訳に使うAIの順番（上から順に使い、だめなら次へ、最後はGoogle翻訳）
const order = computed(() => effectiveOrder(props.settings, profiles.value));
const orderedProfiles = computed(() =>
  order.value
    .map((id) => profiles.value.find((p) => p.id === id))
    .filter((p): p is AIProfile => !!p)
);
const unusedProfiles = computed(() => profiles.value.filter((p) => !order.value.includes(p.id)));
function saveOrder(ids: number[]) {
  emit('update:settings', { ...props.settings, ...settingsForOrder(ids) });
}
function move(index: number, delta: -1 | 1) {
  saveOrder(moveInOrder(order.value, index, delta));
}
function removeFromOrder(id: number) {
  const next = order.value.filter((x) => x !== id);
  saveOrder(next);
  if (next.length === 0) window.showToast(t('setting.ai.todokuStatus.switchedGoogle'), 'success');
}
function addToOrder(id: number) {
  saveOrder([...order.value, id]);
}

function useForTranslation(profile: AIProfile, notify: boolean, extra: Partial<SettingsData> = {}) {
  emit('update:settings', {
    ...props.settings,
    ...extra,
    translation_provider: 'ai',
    ai_translation_profile_id: String(profile.id),
  });
  if (notify)
    window.showToast(t('setting.ai.todokuStatus.switched', { name: profile.name }), 'success');
}

// todoku v0.2.8：APIキーを貼るだけの「翻訳を良くする」画面を開く
function openTranslationSetup() {
  window.dispatchEvent(new CustomEvent('show-translation-setup'));
}

let knownIds: Set<number> | null = null;
onMounted(async () => {
  await fetchProfiles();
  knownIds = new Set(profiles.value.map((p) => p.id));
});

watch(profiles, (list) => {
  if (!knownIds) return;
  const wasEmpty = knownIds.size === 0;
  const added = list.find((p) => !knownIds!.has(p.id));
  knownIds = new Set(list.map((p) => p.id));
  // todoku v0.2.5：AIを初めて入れたら、記事右下のAIチャット欄もオンにする（アプリ側でも同じことをする）
  const chat: Partial<SettingsData> =
    added && wasEmpty && !props.settings.ai_chat_enabled ? { ai_chat_enabled: true } : {};
  if (added && !usingAI.value && !props.settings.ai_translation_profile_id) {
    useForTranslation(added, true, chat);
  } else if (chat.ai_chat_enabled) {
    emit('update:settings', { ...props.settings, ...chat });
  }
});
</script>

<template>
  <SettingGroup
    data-setting-id="setting.ai.todokuStatus.title"
    :icon="PhTranslate"
    :title="t('setting.ai.todokuStatus.title')"
  >
    <div class="px-3 py-2 text-sm leading-relaxed">
      <template v-if="translationProfile">
        <p class="font-medium">
          {{
            t('setting.ai.todokuStatus.usingAI', {
              name: translationProfile.name,
              model: translationProfile.model,
            })
          }}
        </p>
        <p class="text-xs text-text-secondary">{{ t('setting.ai.todokuStatus.fallback') }}</p>
      </template>
      <template v-else>
        <p class="font-medium">{{ t('setting.ai.todokuStatus.usingGoogle') }}</p>
        <button
          v-if="!suggested"
          type="button"
          class="mt-2 rounded bg-accent px-3 py-1.5 text-xs font-medium text-white hover:bg-accent/80"
          data-test="open-translation-setup"
          @click="openTranslationSetup"
        >
          {{ t('setting.ai.todokuStatus.improve') }}
        </button>
      </template>
      <div v-if="profiles.length > 0" class="mt-3" data-test="translation-order">
        <p class="text-xs font-medium">{{ t('setting.ai.todokuStatus.orderTitle') }}</p>
        <p class="mt-0.5 text-xs text-text-secondary">
          {{ t('setting.ai.todokuStatus.orderHelp') }}
        </p>
        <ol class="mt-2 space-y-1">
          <li
            v-for="(profile, index) in orderedProfiles"
            :key="profile.id"
            class="flex items-center gap-2 rounded border border-border px-2 py-1.5"
            data-test="order-item"
          >
            <span class="w-5 text-center text-xs font-semibold text-accent">{{ index + 1 }}</span>
            <span class="min-w-0 flex-1 truncate">
              {{ profile.name }}
              <span class="text-xs text-text-secondary">（{{ profile.model }}）</span>
            </span>
            <button
              type="button"
              class="rounded p-1 hover:bg-bg-tertiary disabled:opacity-30"
              :disabled="index === 0"
              :aria-label="t('setting.ai.todokuStatus.moveUp')"
              data-test="move-up"
              @click="move(index, -1)"
            >
              <PhArrowUp :size="14" />
            </button>
            <button
              type="button"
              class="rounded p-1 hover:bg-bg-tertiary disabled:opacity-30"
              :disabled="index === orderedProfiles.length - 1"
              :aria-label="t('setting.ai.todokuStatus.moveDown')"
              data-test="move-down"
              @click="move(index, 1)"
            >
              <PhArrowDown :size="14" />
            </button>
            <button
              type="button"
              class="rounded px-2 py-0.5 text-xs text-text-secondary hover:bg-bg-tertiary"
              data-test="remove"
              @click="removeFromOrder(profile.id)"
            >
              {{ t('setting.ai.todokuStatus.remove') }}
            </button>
          </li>
          <li
            class="flex items-center gap-2 rounded border border-dashed border-border px-2 py-1.5 text-text-secondary"
            data-test="order-google"
          >
            <span class="w-5 text-center text-xs">{{ orderedProfiles.length + 1 }}</span>
            <span class="flex-1 text-xs">{{ t('setting.ai.todokuStatus.lastGoogle') }}</span>
          </li>
        </ol>
        <div v-if="unusedProfiles.length" class="mt-2">
          <p class="text-xs text-text-secondary">{{ t('setting.ai.todokuStatus.unused') }}</p>
          <div class="mt-1 flex flex-wrap gap-2">
            <button
              v-for="profile in unusedProfiles"
              :key="profile.id"
              type="button"
              class="rounded-md border border-border px-2 py-1 text-xs hover:bg-bg-tertiary"
              data-test="add"
              @click="addToOrder(profile.id)"
            >
              ＋ {{ profile.name }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </SettingGroup>
</template>
