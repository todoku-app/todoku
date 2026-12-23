import { describe, expect, it } from 'vitest';
import { updateErrorMessage } from './todokuUpdateMessages';

describe('updateErrorMessage', () => {
  const t = (key: string) => key;
  it('explains why the app could not replace itself', () => {
    expect(updateErrorMessage(t, 'install_translocated')).toBe(
      'setting.update.installTranslocated'
    );
    expect(updateErrorMessage(t, 'install_not_writable')).toBe('setting.update.installNotWritable');
    expect(updateErrorMessage(t, 'install_verify_failed')).toBe(
      'setting.update.installVerifyFailed'
    );
    expect(updateErrorMessage(t, 'install_failed')).toBe('setting.update.installFailedHelp');
  });
  it('keeps download messages', () => {
    expect(updateErrorMessage(t, 'download_timeout')).toBe('setting.update.downloadTimeout');
    expect(updateErrorMessage(t, 'download_failed')).toBe('setting.update.downloadFailedHelp');
  });
});
