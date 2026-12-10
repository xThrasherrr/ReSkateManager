// Strict lint rules for the panel: type-aware TypeScript, Svelte, unicorn and sonarjs.
import js from '@eslint/js';
import { configs as sonarjs } from 'eslint-plugin-sonarjs';
import svelte from 'eslint-plugin-svelte';
import unicorn from 'eslint-plugin-unicorn';
import globals from 'globals';
import ts from 'typescript-eslint';

export default ts.config(
	{ ignores: ['dist/', '.svelte-kit/', 'node_modules/'] },
	js.configs.recommended,
	...ts.configs.strictTypeChecked,
	...ts.configs.stylisticTypeChecked,
	...svelte.configs.recommended,
	unicorn.configs.recommended,
	sonarjs.recommended,
	{
		languageOptions: {
			globals: { ...globals.browser },
			parserOptions: { projectService: true, extraFileExtensions: ['.svelte'] }
		},
		rules: {
			'no-undef': 'off', // TypeScript already reports undefined names
			'@typescript-eslint/no-unused-vars': [
				'error',
				{ argsIgnorePattern: '^_', varsIgnorePattern: '^_' }
			],
			'@typescript-eslint/explicit-module-boundary-types': 'error',
			'@typescript-eslint/switch-exhaustiveness-check': 'error',
			'@typescript-eslint/strict-boolean-expressions': 'error',
			eqeqeq: ['error', 'always'],
			complexity: ['error', 15],
			'max-depth': ['error', 4],
			// SvelteKit names files +page.svelte, +layout.ts; a casing rule would fight the router
			'unicorn/filename-case': 'off',
			// null is what the API and DOM hand back; banning it means converting at every seam
			'unicorn/no-null': 'off',
			'unicorn/name-replacements': 'off',
			// comment formatting is style, not quality
			'unicorn/single-line-block-comment-style': 'off',
			'unicorn/no-asterisk-prefix-in-documentation-comments': 'off',
			// The panel is a single-page app served from the domain root
			'svelte/no-navigation-without-resolve': 'off'
		}
	},
	{
		files: ['**/*.svelte', '**/*.svelte.ts'],
		languageOptions: { parserOptions: { parser: ts.parser } },
		rules: {
			// shortcut: crashes on Svelte scopes in unicorn 80, re-enable when upstream fixes it
			'unicorn/no-useless-coercion': 'off',
			// assigning $state from a handler is how Svelte components update
			'unicorn/no-top-level-assignment-in-function': 'off'
		}
	},
	{
		files: ['*.config.js', '*.config.ts'],
		languageOptions: { globals: { ...globals.node } }
	}
);
