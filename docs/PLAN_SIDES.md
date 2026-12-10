---
PLAN: "refactor!: eliminar build tags de layout moviendo assets a buildassets/ (S4)"
---

> Read AGENTS.md at the repo root before any change.
> Termina por tu cuenta: ejecuta todas las etapas en orden, corre el delivery check al final y no pauses para pedir permiso ni reportar avances intermedios. Haz commit tras cada etapa y nunca uses `git reset`, `git restore`, `git checkout -- <file>` ni `git stash` sobre tu propio trabajo.

## Tools
```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/sitec/cmd/sitec@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```
Entorno: `GOPRIVATE=webtyp.com/*,github.com/veltylabs/*`, `GOFLAGS=-mod=mod`.

## Ecosystem search
Se verificó en `~/Dev/Project/webtyp` y `~/Dev/Project/veltylabs`:
- `grep -rln 'RenderSheet' ~/Dev/Project/webtyp ~/Dev/Project/veltylabs --include='*.go' | grep -v '/webtyp/layout/'` → **vacío** (0 consumidores externos de `RenderSheet()`).
- `webtyp/sitec/tests/buildassets_test.go` ya implementa y prueba el descubrimiento de `<paquete>/buildassets/{css,svg,js}.go` como funciones de paquete sin build tag (`package buildassets`, `func RenderCSS() *css.Stylesheet`).
- En `webtyp/layout/app/` (`browser.go`, `demo.go`, `peripherals.go`, `screen_watchers.go`), ninguno de los 4 archivos importa `syscall/js` (el único `syscall/js` está en `app/demotest/demotest.go`).
- Decisión: **seguir la convención `buildassets/` de `sitec` y `project-layout`**, sin crear nuevos repos.

## Design gate (`api-design`)
1. **Prior art:**
   - vanilla-extract [`.css.ts`](https://vanilla-extract.style/): los estilos corren en tiempo de compilación y nunca entran al bundle del navegador.
   - SvelteKit [`$lib/server`](https://svelte.dev/docs/kit/server-only-modules): aislamiento por carpeta verificado por el compilador.
   - `webtyp/sitec` (`buildassets_test.go`, `BUILD_DESTINATIONS` D34): cada subpaquete con recursos de build expone `<pkg>/buildassets/{css,svg,js}.go` sin etiquetas `//go:build`.
2. **Novice-name test:**
   - Carpeta `buildassets/` y funciones de paquete `RenderCSS()`, `RenderSheet()`, `RenderSVG()` / `IconSvg()`, `RenderJS()`: nombres estándar ya conocidos por `sitec`.
3. **Complexity ledger:**
   ```
   Conceptos que aprende el dev       +0 / −0 (usa buildassets/ ya definido en project-layout)
   Archivos a tocar para un estilo    +0 / −0 (mismo css.go, en subcarpeta buildassets/)
   Líneas en el sitio de llamada      +0 / −0 (sitec los descubre por grafo)
   Formas de hacer lo mismo           +0 / −1 (muere //go:build !wasm en css.go/svg.go/js.go)
   ```
4. **Where it belongs:**
   - **Acoplamiento:** los subpaquetes de `layout` (`platformd`, `crudview`, `login`, etc.) dejan de importar `css`, `widgetstyle` o `svg/sprite` en el paquete que llega al navegador.
   - **DRY:** una sola convención para todos los assets de build en `layout` (idéntica a `components` y `config/buildassets`).
   - **Cero deuda:** elimina los 17 archivos con `//go:build wasm` / `!wasm` de producción en `webtyp/layout`.
5. **What does this change delete?**
   - Los 12 archivos `css.go`/`svg.go`/`js.go` con `//go:build !wasm` en la raíz de cada subpaquete de `layout` (reemplazados por `<subpkg>/buildassets/`).
   - Las etiquetas `//go:build wasm` en `layout/app/{browser,demo,peripherals,screen_watchers}.go` y `layout/web/client.go`.

## Etapas

### Etapa 1 — Mover assets de build a `buildassets/` (7 subpaquetes, 12 archivos)
En cada subpaquete, crear `<subpkg>/buildassets/` (`package buildassets`, **sin** `//go:build !wasm`) y convertir los métodos receptores en funciones de paquete que construyan un valor cero del struct (ej. `widgetstyle.For(&platformd.Platform{})`), borrando el archivo original:
1. `apiexplorer/css.go`, `apiexplorer/svg.go` → `apiexplorer/buildassets/css.go`, `apiexplorer/buildassets/svg.go`
2. `chatview/css.go` → `chatview/buildassets/css.go`
3. `crudview/css.go`, `crudview/svg.go`, `crudview/js.go` → `crudview/buildassets/{css,svg,js}.go`
4. `landing/css.go` → `landing/buildassets/css.go`
5. `login/css.go` → `login/buildassets/css.go`
6. `platformd/css.go`, `platformd/svg.go` → `platformd/buildassets/{css,svg}.go`
7. `schemaview/css.go`, `schemaview/svg.go` → `schemaview/buildassets/{css,svg}.go`

Reglas exactas:
- Si un `css.go` usaba constantes o helpers privados del subpaquete (como nombres de clases o partes), exportarlos si son parte del contrato del widget (`widget.Part`) o mover las constantes puras de estilo al propio `buildassets/`.
- Actualizar los tests internos de CSS/SVG (`*_css_test.go`, `*_stylesheet_test.go`, `platformd/svg_test.go`, `tests/apiexplorer_css_test.go`) para llamar a `<subpkg>/buildassets.RenderSheet()` / `RenderCSS()` / `IconSvg()`.
- Verificar que ningún paquete fuera de `buildassets/` ni `*_test.go` importe `webtyp.com/css` ni `webtyp.com/widgetstyle` en `layout`.

### Etapa 2 — Quitar `//go:build wasm` en `layout/app/` y `layout/web/client.go`
1. Quitar `//go:build wasm` de:
   - `layout/app/browser.go`
   - `layout/app/demo.go`
   - `layout/app/peripherals.go`
   - `layout/app/screen_watchers.go`
   - `layout/web/client.go`
2. Verificar con `gotest` que `layout/app` compila en nativo y en wasm. (Nota: si `layout/app` usa algún símbolo de `dom` que dependa de `S5`, ejecutar esta etapa tras `S5` o asegurar que `dom` exponga el mismo símbolo en ambos lados.)
3. Mantener `tools.go` (`//go:build tools`, permitido) y `app/demotest/demotest.go` (helper de prueba de navegador; si `gotest` reporta `sides`, moverlo a `app/frontend/demotest` o dejarlo en `tests/`).

### Etapa 3 — Documentación
1. Actualizar `webtyp/layout/docs/ARCHITECTURE.md` y `webtyp/layout/README.md` (≤150 líneas) documentando la ubicación de estilos/SVG/JS en `<subpkg>/buildassets/`.

## Delivery check
- `grep -rl '^//go:build' webtyp/layout --include='*.go' | grep -v '_test.go' | grep -v 'tools.go'` → vacío.
- `gotest` en `webtyp/layout` ✅ con `sides` = 0.
- Verificar en `veltylabs/mjosefa-cms` (con `replace webtyp.com/layout => ../../webtyp/layout`) que `sitec` extrae todos los CSS/SVG de `platformd`, `crudview` y `login` sin regresiones.

| Etapa | Qué | Estado |
|---|---|---|
| 1 | Mover 12 archivos `css.go`/`svg.go`/`js.go` a `<subpkg>/buildassets/` y actualizar tests | 🟢 |
| 2 | Quitar `//go:build wasm` en `layout/app/` y `layout/web/client.go` | 🟢 |
| 3 | Actualizar `README.md` y `docs/ARCHITECTURE.md` | 🟢 |
