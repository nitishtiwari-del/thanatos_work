/** @type {import('jest').Config} */
module.exports = {
  testEnvironment: "jsdom",
  testMatch: ["**/__tests__/**/*-test.[jt]s?(x)"],
  transform: {
    "\\.[jt]sx?$": "./jest-transformer.js",
  },
  globals: {
    __DEV__: true,
  },
  setupFiles: ["./__tests__/setup.ts", "./lib/router/__tests__/setup.ts"],
  moduleNameMapper: {
    "^@remix-run/web-blob$": require.resolve("@remix-run/web-blob"),
    "^@remix-run/web-fetch$": require.resolve("@remix-run/web-fetch"),
    "^@remix-run/web-form-data$": require.resolve("@remix-run/web-form-data"),
    "^@remix-run/web-stream$": require.resolve("@remix-run/web-stream"),
    "^@web3-storage/multipart-parser$": require.resolve(
      "@web3-storage/multipart-parser"
    ),
    // Test helpers that used to live in `packages/router/__tests__/utils`
    "^(\\.\\./)+router/__tests__/utils/(.*)$":
      "<rootDir>/lib/router/__tests__/utils/$2",
    "^react-router$": "<rootDir>/index.ts",
    "^react-router/dom$": "<rootDir>/dom-export.ts",
    // The data router test suite in `lib/router/__tests__` is inherited from
    // the `@remix-run/router` package that was absorbed into `react-router` in
    // v7, and still imports it by name
    "^@remix-run/router$": "<rootDir>/lib/router/index.ts",
  },
};
