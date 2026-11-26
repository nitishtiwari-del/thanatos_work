// In v7, `react-router-dom` is a thin compatibility layer over `react-router`,
// which now contains everything that used to be split across `react-router`,
// `react-router-dom` and `@remix-run/router`.  New code should import directly
// from `react-router`/`react-router/dom`.
export * from "react-router";
export { RouterProvider } from "react-router/dom";
