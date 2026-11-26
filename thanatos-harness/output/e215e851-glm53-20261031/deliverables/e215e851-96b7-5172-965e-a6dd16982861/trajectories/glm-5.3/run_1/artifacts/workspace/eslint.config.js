// @ts-check
const eslint = require('@eslint/js');
const prettierRecommended = require('eslint-plugin-prettier/recommended');
const tsPlugin = require('@typescript-eslint/eslint-plugin');
const tsParser = require('@typescript-eslint/parser');

/**
 * Flat configuration for ESLint 9, carrying over the rules the project has
 * always linted with.
 */
module.exports = [
  { ignores: ['dist/**', 'coverage/**', 'docs/**', '**/*.min.js'] },
  eslint.configs.recommended,
  { files: ['**/*.ts'], languageOptions: { parser: tsParser } },
  ...tsPlugin.configs['flat/recommended'],
  prettierRecommended,
  {
    rules: {
      '@typescript-eslint/no-explicit-any': 'off',
      '@typescript-eslint/no-empty-function': 'off',
      '@typescript-eslint/no-non-null-assertion': 'off',
      '@typescript-eslint/no-unused-vars': [
        'warn',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_' },
      ],
      '@typescript-eslint/no-namespace': 'off',
    },
  },
];
