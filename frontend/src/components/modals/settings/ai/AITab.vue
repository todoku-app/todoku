<script setup lang="ts">
import { computed } from 'vue';
import type { SettingsData } from '@/types/settings';
import { useSettingsAutoSave } from '@/composables/core/useSettingsAutoSave';
import AIProfileList from './AIProfileList.vue';
// todoku: 使用量（トークン数）の欄は出さず、翻訳に使っているAIを平易に出す
import TodokuAIStatus from './TodokuAIStatus.vue';
import AIFeatureSettings from './AIFeatureSettings.vue';

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

// Create a computed ref that returns the settings object
const settingsRef = computed(() => props.settings);

// Use composable for auto-save
useSettingsAutoSave(settingsRef);

// Handler for settings updates from child components
function handleUpdateSettings(updatedSettings: SettingsData) {
  emit('update:settings', updatedSettings);
}
</script>

<template>
  <div class="space-y-3">
    <TodokuAIStatus :settings="settings" @update:settings="handleUpdateSettings" />
    <AIProfileList />
    <AIFeatureSettings :settings="settings" @update:settings="handleUpdateSettings" />
  </div>
</template>

<style scoped></style>
