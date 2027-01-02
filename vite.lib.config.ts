import {defineConfig} from 'vite'
import {resolve} from 'path'
import react from '@vitejs/plugin-react'

/**
 * 库构建配置（产出可发布到 npm 的 dist）
 *
 * 与 vite.config.ts（服务 web_test playground）分离。
 * 参考 expub-tool/vite.config.ts：使用 preserveModules 保留源码模块结构，
 * 让消费者 bundler 能做细粒度 treeshaking（替代旧的 tsup 单入口全量 bundle）。
 *
 * 入口暂只开 index，子路径 exports 待循环依赖完全解耦后再开放。
 */
export default defineConfig({
    plugins: [react()],
    resolve: {
        alias: {
            '@music12': resolve(__dirname, 'typescript'),
            '@note': resolve(__dirname, 'typescript/Note'),
            '@interval': resolve(__dirname, 'typescript/Interval'),
            '@scale': resolve(__dirname, 'typescript/Scale'),
            '@chord': resolve(__dirname, 'typescript/Chord'),
            '@chord-formula': resolve(__dirname, 'typescript/ChordFormula'),
            '@scale-mode': resolve(__dirname, 'typescript/ScaleMode'),
            '@circle-of-fifths': resolve(__dirname, 'typescript/CircleOfFifths'),
            '@find': resolve(__dirname, 'typescript/Find'),
            '@pianokey': resolve(__dirname, 'typescript/PianoKey'),
            '@key-signature': resolve(__dirname, 'typescript/KeySignature'),
            '@common': resolve(__dirname, 'typescript/common'),
            '@factory': resolve(__dirname, 'typescript/factory'),
            '@static-data': resolve(__dirname, 'static-data'),
            // 与 vite.config.ts 保持一致：path 桥接到 browserify 版本
            path: 'path-browserify',
        },
        extensions: ['.ts', '.tsx', '.js', '.jsx'],
    },
    esbuild: {
        minifyIdentifiers: false,
    },
    build: {
        target: 'es2025',
        lib: {
            entry: {
                'index': resolve(__dirname, 'typescript/index.ts'),
                'note': resolve(__dirname, 'typescript/Note/index.ts'),
                'interval': resolve(__dirname, 'typescript/Interval/index.ts'),
                'scale': resolve(__dirname, 'typescript/Scale/index.ts'),
                'chord': resolve(__dirname, 'typescript/Chord/index.ts'),
                'chord-formula': resolve(__dirname, 'typescript/ChordFormula/index.ts'),
                'find': resolve(__dirname, 'typescript/Find/index.ts'),
                'key-signature': resolve(__dirname, 'typescript/KeySignature/index.ts'),
                'radix': resolve(__dirname, 'typescript/common/radix/index.ts'),
                'circle-of-fifths': resolve(__dirname, 'typescript/CircleOfFifths/index.ts'),
                'pianokey': resolve(__dirname, 'typescript/PianoKey/index.ts'),
                'scale-mode': resolve(__dirname, 'typescript/ScaleMode/index.ts'),
                'factory': resolve(__dirname, 'typescript/factory/index.ts'),
            },
            formats: ['es', 'cjs'],
        },
        rollupOptions: {
            // 运行时依赖标为外部，不打进 bundle
            external: ['es-toolkit', 'collect.js', 'chinese-numbering'],
            output: [
                {
                    format: 'es',
                    dir: 'dist/esm',
                    preserveModules: true,
                    preserveModulesRoot: 'typescript',
                    entryFileNames: '[name].mjs',
                },
                {
                    format: 'cjs',
                    dir: 'dist/cjs',
                    preserveModules: true,
                    preserveModulesRoot: 'typescript',
                    entryFileNames: '[name].cjs',
                },
            ],
        },
        sourcemap: true,
        outDir: 'dist',
        emptyOutDir: true,
    },
})
