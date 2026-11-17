import vue from '@vitejs/plugin-vue'

import {defineConfig} from 'vite';
import {UgosViteBuilder} from '@ugreen-nas/builder-open';

const builder = new UgosViteBuilder({
    windowConfig: {
        width: 600,
        height: 600,
    },
    getIgnoreFolder: (c: unknown) => c,
});

export default defineConfig({
    plugins: [vue(), builder.pluginEntry()],
    server: {
        proxy: {
            '/frpc': 'http://127.0.0.1:15443',
        },
    },
});