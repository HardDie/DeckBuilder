// ESLint flat config (ESLint 9+): the rules the old .eslintrc.js had.
import js from '@eslint/js'
import pluginVue from 'eslint-plugin-vue'
import prettierRecommended from 'eslint-plugin-prettier/recommended'
import globals from 'globals'

const production = process.env.NODE_ENV === 'production'

export default [
  { ignores: ['dist/', 'wailsjs/', '*.config.js', '*.config.mjs'] },
  js.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  // Turns off the formatting rules Prettier owns, and reports Prettier's diff as errors.
  prettierRecommended,
  {
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: { ...globals.browser },
    },
    rules: {
      'no-unused-vars': 'warn',
      'vue/no-unused-components': 'warn',
      'no-console': production ? 'warn' : 'off',
      'no-debugger': production ? 'warn' : 'off',
      'vue/multi-word-component-names': 0,
      'vue/max-attributes-per-line': 'off',
      'vue/v-on-event-hyphenation': 'off',
      'prettier/prettier': ['error'],
    },
  },
]
