const tseslint = require("typescript-eslint");
const hooks = require("eslint-plugin-react-hooks");
module.exports = [
  {
    ignores: [
      "node_modules/**",
      "android/**",
      "ios/**",
      ".local/**",
      "dist/**",
      ".expo/**",
    ],
  },
  ...tseslint.configs.recommended,
  {
    plugins: { "react-hooks": hooks },
    rules: {
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "warn",
      "@typescript-eslint/no-unused-vars": [
        "error",
        { argsIgnorePattern: "^_", varsIgnorePattern: "^_" },
      ],
      "@typescript-eslint/no-require-imports": "off",
    },
  },
];
