import { defineConfig } from 'vitest/config';
import path from 'path';

export default defineConfig({
  test: {
    environment: 'jsdom',
    globals: true,
    include: ['test/unit/**/*.{test,spec}.{ts,mts,cts}', 'typescript/**/*.{test,spec}.{ts,mts,cts}']
  },
  resolve: {
    alias: {
      '@music12': path.resolve(__dirname, './typescript'),
      '@note': path.resolve(__dirname, './typescript/Note'),
      '@interval': path.resolve(__dirname, './typescript/Interval'),
      '@scale': path.resolve(__dirname, './typescript/Scale'),
      '@chord': path.resolve(__dirname, './typescript/Chord'),
      '@chord-formula': path.resolve(__dirname, './typescript/ChordFormula'),
      '@scale-mode': path.resolve(__dirname, './typescript/ScaleMode'),
      '@circle-of-fifths': path.resolve(__dirname, './typescript/CircleOfFifths'),
      '@find': path.resolve(__dirname, './typescript/Find'),
      '@pianokey': path.resolve(__dirname, './typescript/PianoKey'),
      '@key-signature': path.resolve(__dirname, './typescript/KeySignature'),
      '@common': path.resolve(__dirname, './typescript/common'),
      '@factory': path.resolve(__dirname, './typescript/factory'),
      '@static-data': path.resolve(__dirname, './static-data')
    }
  }
});
