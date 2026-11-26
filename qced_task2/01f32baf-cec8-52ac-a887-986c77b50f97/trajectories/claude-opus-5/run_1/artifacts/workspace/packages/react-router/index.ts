////////////////////////////////////////////////////////////////////////////////
//#region Types
////////////////////////////////////////////////////////////////////////////////

export type {
  ActionFunction,
  ActionFunctionArgs,
  AgnosticDataIndexRouteObject,
  AgnosticDataNonIndexRouteObject,
  AgnosticDataRouteMatch,
  AgnosticDataRouteObject,
  AgnosticIndexRouteObject,
  AgnosticNonIndexRouteObject,
  AgnosticRouteMatch,
  AgnosticRouteObject,
  DataStrategyFunction,
  DataStrategyFunctionArgs,
  DataStrategyMatch,
  DataStrategyResult,
  ErrorResponse,
  FormEncType,
  FormMethod,
  HTMLFormMethod,
  LazyRouteFunction,
  LoaderFunction,
  LoaderFunctionArgs,
  ParamParseKey,
  Params,
  PathMatch,
  PathParam,
  PathPattern,
  RedirectFunction,
  ShouldRevalidateFunction,
  ShouldRevalidateFunctionArgs,
  TrackedPromise,
  UIMatch,
} from "./lib/router/utils";
export type {
  BrowserHistory,
  BrowserHistoryOptions,
  HashHistory,
  HashHistoryOptions,
  History,
  InitialEntry,
  Location,
  MemoryHistory,
  MemoryHistoryOptions,
  Path,
  To,
} from "./lib/router/history";
export type {
  Blocker,
  BlockerFunction,
  Fetcher,
  GetScrollRestorationKeyFunction,
  HydrationState,
  Navigation,
  RelativeRoutingType,
  RevalidationState,
  Router as DataRouter,
  RouterInit,
  RouterState,
  RouterSubscriber,
  StaticHandler,
  StaticHandlerContext,
} from "./lib/router/router";

export type {
  AwaitProps,
  IndexRouteProps,
  LayoutRouteProps,
  MemoryRouterProps,
  NavigateProps,
  OutletProps,
  PathRouteProps,
  RouteProps,
  RouterProps,
  RouterProviderProps,
  RoutesProps,
} from "./lib/components";
export type {
  DataRouteMatch,
  DataRouteObject,
  IndexRouteObject,
  NavigateOptions,
  Navigator,
  NonIndexRouteObject,
  PatchRoutesOnNavigationFunction,
  PatchRoutesOnNavigationFunctionArgs,
  RouteMatch,
  RouteObject,
} from "./lib/context";
export type { NavigateFunction } from "./lib/hooks";

export type {
  BrowserRouterProps,
  FetcherFormProps,
  FetcherSubmitFunction,
  FetcherSubmitOptions,
  FetcherWithComponents,
  FormProps,
  HashRouterProps,
  HistoryRouterProps,
  LinkProps,
  NavLinkProps,
  NavLinkRenderProps,
  ParamKeyValuePair,
  ScrollRestorationProps,
  SetURLSearchParams,
  SubmitFunction,
  SubmitOptions,
  SubmitTarget,
  URLSearchParamsInit,
} from "./lib/dom/lib";
export type {
  StaticRouterProps,
  StaticRouterProviderProps,
} from "./lib/dom/server";

//#endregion

////////////////////////////////////////////////////////////////////////////////
//#region Routing utilities
////////////////////////////////////////////////////////////////////////////////

export {
  Action as NavigationType,
  createPath,
  parsePath,
} from "./lib/router/history";
export {
  AbortedDeferredError,
  data,
  generatePath,
  getToPathname,
  isRouteErrorResponse,
  joinPaths,
  matchPath,
  matchRoutes,
  normalizePathname,
  redirect,
  redirectDocument,
  replace,
  resolvePath,
  resolveTo,
  stripBasename,
} from "./lib/router/utils";

//#endregion

////////////////////////////////////////////////////////////////////////////////
//#region Components and hooks
////////////////////////////////////////////////////////////////////////////////

export {
  Await,
  MemoryRouter,
  Navigate,
  Outlet,
  Route,
  Router,
  RouterProvider,
  Routes,
  createMemoryRouter,
  createRoutesFromChildren,
  createRoutesFromChildren as createRoutesFromElements,
  renderMatches,
} from "./lib/components";
export {
  useActionData,
  useAsyncError,
  useAsyncValue,
  useBlocker,
  useHref,
  useInRouterContext,
  useLoaderData,
  useLocation,
  useMatch,
  useMatches,
  useNavigate,
  useNavigation,
  useNavigationType,
  useOutlet,
  useOutletContext,
  useParams,
  useResolvedPath,
  useRevalidator,
  useRouteError,
  useRouteLoaderData,
  useRoutes,
} from "./lib/hooks";

export {
  BrowserRouter,
  Form,
  HashRouter,
  Link,
  NavLink,
  ScrollRestoration,
  createBrowserRouter,
  createHashRouter,
  unstable_HistoryRouter,
  unstable_usePrompt,
  useBeforeUnload,
  useFetcher,
  useFetchers,
  useFormAction,
  useLinkClickHandler,
  useSearchParams,
  useSubmit,
  useViewTransitionState,
} from "./lib/dom/lib";
export { createSearchParams } from "./lib/dom/dom";

// Server rendering APIs, previously published as `react-router-dom/server`
export {
  StaticRouter,
  StaticRouterProvider,
  createStaticHandler,
  createStaticRouter,
} from "./lib/dom/server";

//#endregion

///////////////////////////////////////////////////////////////////////////////
// DANGER! PLEASE READ ME!
// We provide these exports as an escape hatch in the event that you need any
// routing data that we don't provide an explicit API for. With that said, we
// want to cover your use case if we can, so if you feel the need to use these
// we want to hear from you. Let us know what you're building and we'll do our
// best to make sure we can support you!
//
// We consider these exports an implementation detail and do not guarantee
// against any breaking changes, regardless of the semver release. Use with
// extreme caution and only if you understand the consequences. Godspeed.
///////////////////////////////////////////////////////////////////////////////

/** @internal */
export type {
  RouteManifest as UNSAFE_RouteManifest,
  DataWithResponseInit as UNSAFE_DataWithResponseInit,
} from "./lib/router/utils";
/** @internal */
export {
  DeferredData as UNSAFE_DeferredData,
  ErrorResponseImpl as UNSAFE_ErrorResponseImpl,
  convertRouteMatchToUiMatch as UNSAFE_convertRouteMatchToUiMatch,
  convertRoutesToDataRoutes as UNSAFE_convertRoutesToDataRoutes,
  decodePath as UNSAFE_decodePath,
  getResolveToMatches as UNSAFE_getResolveToMatches,
} from "./lib/router/utils";
/** @internal */
export {
  invariant as UNSAFE_invariant,
  warning as UNSAFE_warning,
} from "./lib/router/history";
/** @internal */
export {
  DataRouterContext as UNSAFE_DataRouterContext,
  DataRouterStateContext as UNSAFE_DataRouterStateContext,
  FetchersContext as UNSAFE_FetchersContext,
  LocationContext as UNSAFE_LocationContext,
  NavigationContext as UNSAFE_NavigationContext,
  RouteContext as UNSAFE_RouteContext,
  ViewTransitionContext as UNSAFE_ViewTransitionContext,
} from "./lib/context";
/** @internal */
export { mapRouteProperties as UNSAFE_mapRouteProperties } from "./lib/components";
/** @internal */
export {
  useRouteId as UNSAFE_useRouteId,
  useRoutesImpl as UNSAFE_useRoutesImpl,
} from "./lib/hooks";
/** @internal */
export { UNSAFE_useScrollRestoration } from "./lib/dom/lib";
