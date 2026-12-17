> Lee `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> Termina por tu cuenta: cuando `gotest` y `langc sync .` pasen y la documentación esté al día, haz commit, push y abre el PR sin preguntar. Si te bloqueas 30 minutos, abre el PR indicando qué falla.

# Plan: Aviso y acción de segundo factor en `crudview` y menú de usuario en `layout/app` (D1, D5, D7)

## Herramientas
```bash
go install webtyp.com/devflow/cmd/gotest@latest
go install webtyp.com/lang/cmd/langc@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Búsqueda en el ecosistema
- `grep -rn "OnLoadError" ~/Dev/Project/webtyp/layout`: `crudview/crudview.go` reporta fallos de carga vía `OnLoadError` / `Notifier` (`reload_error_test.go:41-68`), sin distinguir un 401 `router.ChallengeMFARequired`.
- `grep -rn "UserActions" ~/Dev/Project/webtyp/layout/app`: `layout/app/browser.go:130-138` construye `UserActions` solo con «Log out».
- Decisión: **extender** `layout/crudview` y `layout/app` usando `view.SecondFactor` (`webtyp.com/view`) y `rpc.Error.Challenge` (`webtyp.com/rpc`).

## Puerta de diseño API (`api-design`)
1. **Arte previo:**
   - RFC 9470 §3: <https://datatracker.ietf.org/doc/html/rfc9470#section-3>
   - GitHub Sudo Mode: <https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/sudo-mode>
   - Passkeys.dev Bootstrapping: <https://www.passkeys.dev/docs/use-cases/bootstrapping/>
   Ante un 401 MFA, la lista muestra el motivo y la acción para verificar o registrar el segundo factor sin salir de la pantalla.
2. **Prueba del nombre para novatos:** `SecondFactor view.SecondFactor` en `crudview.Config` / `CrudView`, y texto «This section requires a second factor» / «Verify with passkey» / «Register passkey».
3. **Libro de complejidad:**
   - Conceptos nuevos: +0 (reutiliza `view.SecondFactor`) / −0
   - Archivos a tocar: +3 (`crudview/crudview.go`, `app/browser.go`, `tests`) / −0
   - Líneas en consumidor: +1 (`SecondFactor: d.SecondFactor` cuando usa `crudview`) / −0
   - Formas de hacer lo mismo: +0 / −0
4. **Dónde pertenece:** en `webtyp/layout` (`crudview` y `app`), porque `layout` dibuja listas y menú de usuario sin importar `auth/passkey`.
5. **Qué borra este cambio:** elimina el estado silencioso «0 / 0» o error genérico cuando falla por `ChallengeMFARequired`.

## APIs usadas
- `view.SecondFactor` (`Verify(done func(error))`, `Enroll(code string, done func(error))`)
- `rpc.Error.Challenge`, `router.ChallengeMFARequired`

## Etapas

### Etapa 1 — Prueba TDD en rojo
Archivo: `crudview/second_factor_test.go`, `docs/TESTS.md`.
Escribir `TestCrudView_Reload_MFARequiredShowsSecondFactorAction` con un `Presenter` que devuelve `&rpc.Error{Status: 401, Challenge: router.ChallengeMFARequired}`: verificar que se muestra el aviso «This section requires a second factor» y que al activar la acción llama a `SecondFactor.Verify` y recarga.

### Etapa 2 — `crudview` y `layout/app`
Archivos: `crudview/crudview.go`, `app/browser.go`.
- En `crudview`, cuando `Reload` recibe `*rpc.Error` con `Challenge == router.ChallengeMFARequired`, mostrar tarjeta de segundo factor con botón «Verify with passkey» (llama `SecondFactor.Verify` y `Reload()`) y enlace/opción «Register passkey» (pide código de invitación y llama `SecondFactor.Enroll(code, ...)` + `Reload()`).
- En `layout/app/browser.go:130`, si `s.SecondFactor != nil`, agregar botón «Register passkey» en `UserActions` del `usermenu`.

### Etapa 3 — Traducciones (`langc`) y documentación
- Correr `langc sync .` y completar `lang.json`.
- Actualizar `README.md`, `docs/ARCHITECTURE.md` y `docs/TESTS.md`.

## Verificación de entrega
- `gotest` y `langc sync .` en verde.
