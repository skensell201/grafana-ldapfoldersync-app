import { AppPlugin } from '@grafana/data';
import { AppConfig } from './components/AppConfig';
import { MappingsPage } from './components/MappingsPage';
import { AppSettings, AppSecureSettings } from './types';

export const plugin = new AppPlugin<AppSettings>()
  .setRootPage(MappingsPage)
  .addConfigPage({
    title: 'Configuration',
    icon: 'cog',
    body: AppConfig,
    id: 'configuration',
  });

// re-exported so components can share the same settings shape
export type { AppSettings, AppSecureSettings };
