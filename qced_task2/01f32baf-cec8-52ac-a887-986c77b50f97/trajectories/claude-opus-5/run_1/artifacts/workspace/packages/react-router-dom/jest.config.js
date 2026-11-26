/** @type {import('jest').Config} */
module.exports = {
  testEnvironment: "jsdom",
  testMatch: ["**/__tests__/*-test.[jt]s?(x)"],
  transform: {
    "\\.[jt]sx?$": "./jest-transformer.js",
  },
  globals: {
    __DEV__: true,
  },
  setupFiles: ["./__tests__/setup.ts"],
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
      "<rootDir>/../react-router/lib/router/__tests__/utils/$2",
    // `react-router` now declares an `exports` map, so deep imports of its test
    // helpers have to be mapped explicitly
    "^react-router/__tests__/(.*)$": "<rootDir>/../react-router/__tests__/$1",
    "^@remix-run/router$": "<rootDir>/../react-router/lib/router/index.ts",
    "^react-router$": "<rootDir>/../react-router/index.ts",
    "^react-router/dom$": "<rootDir>/../react-router/dom-export.ts",
    "^react-router-dom$": "<rootDir>/index.ts",
    // `react-router-dom/server` was collapsed into `react-router` in v7 -- this
    // keeps the inherited test suite pointed at the implementation
    "^react-router-dom/server$": "<rootDir>/../react-router/lib/dom/server.tsx",
  },
};
