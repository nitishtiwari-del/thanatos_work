// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package fiber

import (
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// mountFields holds the state an app needs to keep track of the apps that were
// mounted into it, and of the prefix it was itself mounted under.
type mountFields struct {
	// Mounted and main apps
	appList map[string]*App
	// Prefix of the app if it was mounted
	mountPath string
	// Ordered list of the keys of appList, shortest prefix first
	appListKeys []string
	// check added routes of sub-apps
	subAppsRoutesAdded sync.Once
	// check mounted apps
	subAppsProcessed sync.Once
}

// newMountFields returns a new mountFields instance for app.
func newMountFields(app *App) *mountFields {
	return &mountFields{
		appList:     map[string]*App{"": app},
		appListKeys: make([]string, 0),
	}
}

// mount attaches another app instance as a sub-router along a routing path.
//
// It is the implementation behind App.Use(prefix, subApp) and replaces the
// dedicated App.Mount method of Fiber v2.
func (app *App) mount(prefix string, subApp *App) Router {
	prefix = strings.TrimRight(prefix, "/")
	if prefix == "" {
		prefix = "/"
	}

	// Support for configs of mounted-apps and sub-apps
	for mountedPrefixes, subApp := range subApp.mountFields.appList {
		path := getGroupPath(prefix, mountedPrefixes)

		subApp.mountFields.mountPath = path
		app.mountFields.appList[path] = subApp
	}

	// register mounted group
	mountGroup := &Group{Prefix: prefix, app: subApp}
	app.register([]string{methodUse}, prefix, mountGroup)

	// Execute onMount hooks
	if err := subApp.hooks.executeOnMountHooks(app); err != nil {
		panic(err)
	}

	return app
}

// mount attaches another app instance as a sub-router along a routing path of
// the group. It is the implementation behind Group.Use(prefix, subApp).
func (grp *Group) mount(prefix string, subApp *App) Router {
	groupPath := getGroupPath(grp.Prefix, prefix)
	groupPath = strings.TrimRight(groupPath, "/")
	if groupPath == "" {
		groupPath = "/"
	}

	// Support for configs of mounted-apps and sub-apps
	for mountedPrefixes, subApp := range subApp.mountFields.appList {
		path := getGroupPath(groupPath, mountedPrefixes)

		subApp.mountFields.mountPath = path
		grp.app.mountFields.appList[path] = subApp
	}

	// register mounted group
	mountGroup := &Group{Prefix: groupPath, app: subApp}
	grp.app.register([]string{methodUse}, groupPath, mountGroup)

	// Execute onMount hooks
	if err := subApp.hooks.executeOnMountHooks(grp.app); err != nil {
		panic(err)
	}

	return grp
}

// MountPath retrieves the mount path of the app
func (app *App) MountPath() string {
	return app.mountFields.mountPath
}

// hasMountedApps Checks if there are any mounted apps in the current application.
func (app *App) hasMountedApps() bool {
	return len(app.mountFields.appList) > 1
}

// mountStartupProcess handles the startup process of mounted apps by appending
// sub-app routes, generating app list keys, and processing sub-app routes.
func (app *App) mountStartupProcess() {
	if !app.hasMountedApps() {
		return
	}

	// add routes of sub-apps
	app.mountFields.subAppsProcessed.Do(func() {
		app.appendSubAppLists(app.mountFields.appList)
		app.generateAppListKeys()
	})
	// adds the routes of the sub-apps to the current application
	app.mountFields.subAppsRoutesAdded.Do(func() {
		app.processSubAppsRoutes()
	})
}

// generateAppListKeys generates app list keys for Render, should work after appendSubAppLists
func (app *App) generateAppListKeys() {
	for key := range app.mountFields.appList {
		app.mountFields.appListKeys = append(app.mountFields.appListKeys, key)
	}

	sort.Slice(app.mountFields.appListKeys, func(i, j int) bool {
		return len(app.mountFields.appListKeys[i]) < len(app.mountFields.appListKeys[j])
	})
}

// appendSubAppLists supports nested for sub apps
func (app *App) appendSubAppLists(appList map[string]*App, parent ...string) {
	// Optional parent parameter that's passed unused, only to recursive calls
	var parentPath string
	if len(parent) > 0 {
		parentPath = parent[0]
	}

	for prefix, subApp := range appList {
		// skip real app
		if prefix == "" {
			continue
		}

		if parentPath != "" {
			prefix = getGroupPath(parentPath, prefix)
		}

		if _, ok := app.mountFields.appList[prefix]; !ok {
			app.mountFields.appList[prefix] = subApp
		}

		// The first element of appList is always the app itself. If there are
		// no other sub apps, we should not loop.
		if len(subApp.mountFields.appList) > 1 {
			app.appendSubAppLists(subApp.mountFields.appList, prefix)
		}
	}
}

// processSubAppsRoutes adds routes of sub-apps recursively when the server is started
func (app *App) processSubAppsRoutes() {
	for prefix, subApp := range app.mountFields.appList {
		// skip real app
		if prefix == "" {
			continue
		}
		// process the inner routes
		if subApp.hasMountedApps() {
			subApp.mountFields.subAppsRoutesAdded.Do(func() {
				subApp.processSubAppsRoutes()
			})
		}
	}

	// Iterate over the stack of the parent app
	for m := range app.stack {
		// Iterate over each route in the stack
		stackLen := len(app.stack[m])
		for i := 0; i < stackLen; i++ {
			route := app.stack[m][i]
			// Check if the route has a mounted app
			if !route.mount {
				continue
			}

			// Create a slice to hold the sub-app's routes
			subRoutes := make([]*Route, len(route.group.app.stack[m]))

			// Iterate over the sub-app's routes
			for j, subAppRoute := range route.group.app.stack[m] {
				// Clone the sub-app's route
				subAppRouteClone := app.copyRoute(subAppRoute)

				// Add the parent route's path as a prefix to the sub-app's route
				app.addPrefixToRoute(route.path, subAppRouteClone)

				// Add the sub-app's route to the slice of sub-app routes
				subRoutes[j] = subAppRouteClone
			}

			// Insert the sub-app's routes into the parent app's stack, replacing
			// the placeholder route that the mount registered.
			newStack := make([]*Route, len(app.stack[m])+len(subRoutes)-1)
			copy(newStack[:i], app.stack[m][:i])
			copy(newStack[i:i+len(subRoutes)], subRoutes)
			copy(newStack[i+len(subRoutes):], app.stack[m][i+1:])
			app.stack[m] = newStack

			// Increase the stack length to include the sub-app's routes and
			// re-examine the route that now sits at the current index
			stackLen += len(subRoutes) - 1
			i--
		}
	}

	// The mount placeholders are gone and the sub-app handlers took their
	// place, so the handler count has to be recomputed. A middleware route is
	// stored once per HTTP method, hence it is only counted for the first one.
	var handlersCount uint32
	for m := range app.stack {
		for _, route := range app.stack[m] {
			if !route.use || m == 0 {
				handlersCount += uint32(len(route.Handlers)) //nolint:gosec // the handler count cannot overflow uint32 in practice
			}
		}
	}
	atomic.StoreUint32(&app.handlersCount, handlersCount)

	app.routesRefreshed = true
}
