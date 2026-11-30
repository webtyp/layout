# API Explorer

A layout module to browse and interact with the server's API via `/_routes`.

## Security Warning

**Never expose `/_routes` or this screen publicly in production — the permission map of a service is a map of what to attack.**

Mount the introspection route with strict permissions:
```go
router.MountIntrospection(...).Requires("api_explorer", model.Read)
```

Show the module only to roles that hold that permission via `platformd` gating.

An app with a server hands its tools already built: `app.Tools{Screens: []layout.DevScreen{apiexplorer.Screen(apiexplorer.FromServer()), schemaview.Screen(schemaview.FromServer())}}` (that is what `devtools.Menu()` returns with `-tags dev`). `layout/app` names no tool, so an app built without them never carries their code to the browser. A demo uses `app.LocalTools([]crud.Module{mod}, ddl.Step{Name: "shop", Run: migrate.Migrate})` to build them from in-process data. Passing no tools (`app.Tools{}`) leaves the whole group out.
