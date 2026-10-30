import { contextBridge } from 'electron';

contextBridge.exposeInMainWorld('desktopApi', {
	platform: process.platform,
	isDesktop: true,
	appVersion: process.env.npm_package_version || '2.46.0',
});
