# Acciones en lote — el contrato compartido

Estas firmas son el eje del plan. Las escribe `view`; las consumen `layout` y
los módulos de cada aplicación. **Ningún plan puede cambiarlas por su cuenta.**

```go
// Una sola interfaz por capacidad. Todas plurales desde el día uno: el caso de
// un solo registro es N=1, no un camino aparte. Se descubren por type
// assertion, exactamente como hoy.

type Saver interface {
    // Crea o reemplaza registros enteros. El alta con "+" y el guardado tras
    // editar una ficha en el formulario.
    Save(recs ...model.Model) error
}

type Updater interface {
    // Parchea SÓLO las columnas nombradas en fields, sobre todos los ids, en
    // una sola sentencia. rec aporta los valores (es el registro del
    // formulario, ya validado); fields dice qué columnas escribir.
    //
    // No es un mapa nombre→valor: los valores se quedan dentro del struct
    // tipado que genera ormc, que es justamente el punto de model.Model. Cero
    // reflexión, cero `any`.
    Update(ids []string, rec model.Model, fields []string) error
}

type Deleter interface {
    Delete(ids ...string) error
}
```

**Nota para quien implemente:** `fields` encaja exacto con
`form.DirtyFields() []string` (plan de `form`) y con el subconjunto de columnas
de `orm.DB.UpdateFields` (plan de `orm`). Los tres hablan de nombres de campo
del `Schema()`, en el mismo formato. No inventes una conversión.

### Editar UN registro vs. editar en lote — no confundir

`Updater` **no es** "editar" a secas. Editar un registro cargado en el
formulario ya funciona sin `Updater`: tap en la fila → carga en el formulario →
`crudview.autoSaveAction` persiste cada campo al confirmarlo, vía
`Saver.Save(registro completo)`. Eso es lo que dice el comentario de `Saver`
arriba ("el guardado tras editar una ficha").

`Updater` / el botón `✏` es **el modo lote**: marcar N filas y aplicar un
parche por columnas a todas de una vez. Es una capacidad aparte, no "la U de
CRUD que faltaba". El "N=1 no es un camino aparte" de este documento se refiere
a que `Saver`/`Deleter`/`Updater` son **variádicos/plurales** (una implementación
sirve para N=1 y N>1), **no** a cambiar `Save` por `Update` en la edición suelta
— eso contradiría el reparto de arriba y traería el lost-update a un caso donde
no aplica.

Cada afordancia del pie de `crudview` se pinta solo si su capacidad está
presente (type assertion en render): la creación (`+`) ↔ `Saver`, `🗑` ↔
`Deleter`, `✏` ↔ `Updater`. El botón toggle siempre existe porque también es el
`↺` que sale del modo selección; su estado `+` va **deshabilitado** cuando no
hay `Saver`. Una vista sin ninguna de las tres es una lista de solo lectura.
