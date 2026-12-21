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
const suggested = computed(
  () => profiles.value.find((p) => p.is_default) ?? profiles.value[0]
);

function useForTranslation(profile: AIProfile, notify: boolean, extra: Partial<SettingsData> = {}) {
  emit('update:settings', {
    ...props.settings,
    ...extra,
    translation_provider: 'ai',
    ai_translation_profile_id: String(profile.id),
  });
  if (notify) window.showToast(t('setting.ai.todokuStatus.switched', { name: profile.name }), 'success');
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
        <button
          v-if="suggested"
          type="button"
          class="mt-2 rounded-md border border-border px-3 py-1 text-xs font-medium text-accent hover:bg-bg-tertiary"
          @click="useForTranslation(suggested, true)"
        >
          {{ t('setting.ai.todokuStatus.useThis', { name: suggested.name }) }}
        </button>
      </template>
    </div>
  </SettingGroup>
</template>
