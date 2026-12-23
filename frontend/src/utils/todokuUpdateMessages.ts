// todoku v0.3.5：アプリの中での更新が止まったときの理由を、平易な文にする。
// download_* は取ってくるとき、install_* は確かめて入れ替えるとき（どれも今の版のまま使える）。
type Translate = (key: string) => string;

export function updateErrorMessage(t: Translate, code: string): string {
  switch (code) {
    case 'download_verification_failed':
      return t('setting.update.downloadVerificationFailed');
    case 'download_proxy_error':
      return t('setting.update.downloadProxyError');
    case 'download_timeout':
      return t('setting.update.downloadTimeout');
    case 'download_network_error':
      return t('setting.update.downloadNetworkError');
    case 'download_server_error':
      return t('setting.update.downloadServerError');
    case 'install_translocated':
      return t('setting.update.installTranslocated');
    case 'install_not_writable':
      return t('setting.update.installNotWritable');
    case 'install_not_app':
      return t('setting.update.installNotApp');
    case 'install_verify_failed':
      return t('setting.update.installVerifyFailed');
    default:
      return code.startsWith('install_')
        ? t('setting.update.installFailedHelp')
        : t('setting.update.downloadFailedHelp');
  }
}
