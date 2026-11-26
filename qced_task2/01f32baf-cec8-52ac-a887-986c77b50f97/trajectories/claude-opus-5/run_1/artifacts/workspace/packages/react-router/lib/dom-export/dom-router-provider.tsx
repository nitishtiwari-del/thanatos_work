import * as React from "react";
import * as ReactDOM from "react-dom";

import type { RouterProviderProps } from "../../index";
import { RouterProvider as BaseRouterProvider } from "../../index";

export function RouterProvider(
  props: Omit<RouterProviderProps, "flushSync">
): React.ReactElement {
  return <BaseRouterProvider flushSync={ReactDOM.flushSync} {...props} />;
}
