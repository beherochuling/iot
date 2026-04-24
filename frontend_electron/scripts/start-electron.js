const { spawn } = require('child_process');
const path = require('path');

const isDev = process.argv.includes('--dev');
const electronCli = require.resolve('electron/cli.js');
const env = {
  ...process.env
};

if (isDev) {
  env.VITE_DEV_SERVER_URL = env.VITE_DEV_SERVER_URL || 'http://127.0.0.1:5173';
}

const child = spawn(process.execPath, [electronCli, '.'], {
  cwd: path.join(__dirname, '..'),
  env,
  stdio: 'inherit',
  shell: false
});

child.on('exit', (code) => {
  process.exit(code ?? 0);
});
