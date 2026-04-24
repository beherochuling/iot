const { contextBridge } = require('electron');

contextBridge.exposeInMainWorld('BeeSoftIot', {
  appName: 'BeeSoftIot',
  platform: process.platform,
  apiBaseUrl: 'http://localhost:8080'
});
