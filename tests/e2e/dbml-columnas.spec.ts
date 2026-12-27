// 006 · UI-TEST-085 a UI-TEST-088 (RF-055h, UI-DEC-022) contra la server build
// con el Go real: seleccionar columnas y editarlas desde la pantalla.
import { expect, test, type Page } from "@playwright/test";
import { readFileSync, writeFileSync } from "node:fs";
import { abrir } from "./ayuda";
import { abrirCarpeta, abrirDocumento, cerrarTodo, conceder, copiaProyecto, editor } from "./proyectos/ayuda";

test.beforeEach(async ({ page }) => {
  await abrir(page);
});

test.afterEach(async ({ page }) => {
  await cerrarTodo(page);
});

const VENTAS = `Table clientes {
  id integer [pk]
  nombre varchar
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}
`;

const PARCIAL = `TablePartial auditoria {
  creado timestamp
  autor varchar
}

Table clientes {
  id integer [pk]
  ~auditoria
}

Table pedidos {
  id integer [pk]
  ~auditoria
}
`;

async function abrirModelo(page: Page, nombre: string, fuente: string, escritura = true) {
  const p = copiaProyecto(nombre);
  writeFileSync(p.documento, fuente);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, escritura ? { escritura: true } : { lectura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  return p;
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ has: page.locator(".nodo__titulo", { hasText: new RegExp(`^${texto}$`) }) });
const fila = (page: Page, tabla: string, columna: string) => nodo(page, tabla).locator("[data-columna]").filter({ has: page.locator(".nodo__nombre", { hasText: new RegExp(`^${columna}$`) }) });
const inspector = (page: Page) => page.locator("[data-region='UI-REG-008']");
/** Con el ratón: la primera pulsación selecciona la tabla y la segunda, la columna. */
async function pulsarColumna(page: Page, tabla: string, columna: string) {
  await nodo(page, tabla).locator(".nodo__cab").click();
  await fila(page, tabla, columna).click();
}
const informe = (page: Page) => inspector(page).getByTestId("edicion-informe");

/** Abre la vista estructurada y selecciona una columna solo con el teclado. */
async function elegirColumna(page: Page, tabla: string, columna: string) {
  const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
  if (!(await arbol.isVisible())) {
    await page.getByRole("button", { name: "Estructura del diagrama" }).focus();
    await page.keyboard.press("Enter");
  }
  const rama = arbol.getByRole("treeitem", { name: new RegExp(`^tabla ${tabla},`) });
  await rama.focus();
  if ((await rama.getAttribute("aria-expanded")) === "false") await page.keyboard.press("ArrowRight");
  const item = arbol.getByRole("treeitem", { name: new RegExp(`^columna ${columna}, `) }).first();
  await expect(item).toBeVisible();
  await item.focus();
  await page.keyboard.press("Enter");
  await expect(item).toHaveAttribute("aria-selected", "true");
  await expect(inspector(page).getByRole("heading", { name: `Columna ${tabla}.${columna}` })).toBeVisible();
}

test("UI-TEST-085: pulsar la fila de una columna en el lienzo selecciona la columna, la marca y muestra sus operaciones sin mover la tabla", async ({ page }) => {
  await abrirModelo(page, "ColumnaRaton", VENTAS);
  // La primera pulsación sobre una fila selecciona la tabla, como antes.
  await fila(page, "clientes", "nombre").click();
  await expect(inspector(page).getByRole("button", { name: "Borrar columna" })).toHaveCount(0);
  await fila(page, "clientes", "nombre").click();
  await expect(fila(page, "clientes", "nombre")).toHaveAttribute("aria-current", "true");
  await expect(inspector(page).getByRole("heading", { name: "Columna clientes.nombre" })).toBeVisible();
  await expect(inspector(page).getByRole("button", { name: "Borrar columna" })).toBeEnabled();
  await expect(inspector(page).getByRole("textbox", { name: "Tipo de dato" })).toHaveValue("varchar");
  await expect(inspector(page).getByRole("button", { name: "Mover", exact: true })).toHaveCount(0);
  await expect(inspector(page).getByText("Las columnas usan el estilo de su tabla.")).toBeVisible();
  // Las flechas del lienzo no mueven una columna.
  const antes = await nodo(page, "clientes").getAttribute("style");
  await nodo(page, "clientes").focus();
  await page.keyboard.press("ArrowRight");
  await page.waitForTimeout(500);
  expect(await nodo(page, "clientes").getAttribute("style")).toBe(antes);
  // Pulsar la cabecera vuelve a seleccionar la tabla.
  await nodo(page, "clientes").locator(".nodo__cab").click();
  await expect(fila(page, "clientes", "nombre")).not.toHaveAttribute("aria-current", "true");
  await expect(inspector(page).getByRole("button", { name: "Borrar columna" })).toHaveCount(0);
});

test("UI-TEST-086: solo con teclado, renombrar, cambiar tipo y nulabilidad, borrar con diferencias y deshacer", async ({ page }) => {
  const p = await abrirModelo(page, "ColumnaTeclado", VENTAS);
  await elegirColumna(page, "clientes", "nombre");
  await page.keyboard.press("F2");
  const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes.nombre" });
  await expect(campo).toBeFocused();
  await campo.fill("apodo");
  await campo.press("Enter");
  await expect(informe(page)).toContainText("Cambios aplicados en 1 documentos.");
  await expect(editor(page)).toContainText("apodo varchar");

  await elegirColumna(page, "clientes", "apodo");
  const tipo = inspector(page).getByRole("textbox", { name: "Tipo de dato" });
  await tipo.focus();
  await tipo.fill("text");
  await tipo.press("Enter");
  await expect(editor(page)).toContainText("apodo text");

  const exigir = inspector(page).getByRole("button", { name: "No permitir nulos (NOT NULL)" });
  await expect(exigir).toBeEnabled();
  await exigir.focus();
  await page.keyboard.press("Enter");
  await expect(editor(page)).toContainText("apodo text [not null]");
  await expect(inspector(page).getByText("No admite valores nulos.")).toBeVisible();

  await inspector(page).getByRole("button", { name: "Borrar columna" }).focus();
  await page.keyboard.press("Enter");
  const dialogo = page.getByRole("dialog", { name: "Borrar clientes.apodo" });
  await expect(dialogo).toBeVisible();
  await expect(editor(page)).toContainText("apodo");
  await dialogo.getByRole("button", { name: /^Aplicar \d+ cambios?$/ }).focus();
  await page.keyboard.press("Enter");
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).not.toContainText("apodo");
  await expect(fila(page, "clientes", "apodo")).toHaveCount(0);

  await inspector(page).getByRole("button", { name: "Deshacer" }).focus();
  await page.keyboard.press("Enter");
  await expect(editor(page)).toContainText("apodo text [not null]");
  // La fuente en disco no cambia hasta guardar.
  expect(readFileSync(p.documento, "utf8")).toBe(VENTAS);
});

test("UI-TEST-087: renombrar una columna de un parcial compartido nombra la otra tabla; cancelar no cambia y aplicar cambia el parcial", async ({ page }) => {
  await abrirModelo(page, "ColumnaParcial", PARCIAL);
  await pulsarColumna(page, "clientes", "autor");
  const renombrar = async () => {
    await page.keyboard.press("F2");
    const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes.autor" });
    await campo.fill("creado_por");
    await campo.press("Enter");
  };
  await renombrar();
  const dialogo = page.getByRole("dialog", { name: "Renombrar clientes.autor → creado_por" });
  const aviso = dialogo.getByTestId("tablas-afectadas");
  await expect(aviso).toContainText("Este cambio afecta también a otras tablas que comparten la definición:");
  await expect(aviso.getByRole("listitem")).toHaveText(["pedidos"]);
  await dialogo.getByRole("button", { name: "Cancelar" }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("autor varchar");
  await expect(editor(page)).not.toContainText("creado_por");

  await renombrar();
  await dialogo.getByRole("button", { name: /^Aplicar \d+ cambios?$/ }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("creado_por varchar");
  await expect(fila(page, "pedidos", "creado_por")).toHaveCount(1);
});

test("UI-TEST-088: en solo lectura las operaciones de la columna aparecen deshabilitadas con su motivo", async ({ page }) => {
  await abrirModelo(page, "ColumnaLectura", VENTAS, false);
  await elegirColumna(page, "clientes", "nombre");
  for (const nombre of ["Renombrar columna (F2)", "Borrar columna", "Cambiar tipo", "No permitir nulos (NOT NULL)"]) {
    const boton = inspector(page).getByRole("button", { name: nombre });
    await expect(boton).toBeDisabled();
    await expect(boton).toHaveAccessibleDescription("El documento es de solo lectura.");
  }
  await expect(inspector(page).getByRole("textbox", { name: "Tipo de dato" })).toBeDisabled();
});

test("UI-TEST-089: renombrar una columna referenciada muestra la referencia en las diferencias y la actualiza; un nombre repetido se explica", async ({ page }) => {
  await abrirModelo(page, "ColumnaReferenciada", VENTAS);
  await elegirColumna(page, "clientes", "nombre");
  await page.keyboard.press("F2");
  const repetido = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes.nombre" });
  await repetido.fill("id");
  await repetido.press("Enter");
  await expect(inspector(page).getByText("Ya existe un elemento con ese nombre.").first()).toBeVisible();
  await repetido.press("Escape");

  await elegirColumna(page, "clientes", "id");
  await page.keyboard.press("F2");
  const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes.id" });
  await campo.fill("codigo");
  await campo.press("Enter");
  const dialogo = page.getByRole("dialog", { name: "Renombrar clientes.id → codigo" });
  // La definición y la referencia de la otra tabla, una línea por cambio.
  await expect(dialogo.getByRole("listitem")).toHaveText(["id codigo", "id codigo"]);
  // Que la referencia siga apuntando a la columna no afecta a otra tabla.
  await expect(dialogo.getByTestId("tablas-afectadas")).toHaveCount(0);
  await expect(editor(page)).toContainText("ref: > clientes.id");
  await dialogo.getByRole("button", { name: /^Aplicar \d+ cambios?$/ }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("codigo integer [pk]");
  await expect(editor(page)).toContainText("cliente_id integer [ref: > clientes.codigo]");
});

const CON_EXPRESION = `Table clientes {
  id integer [pk]
  edad integer [check: \`edad > 0\`]
}
`;

test("UI-TEST-090: renombrar una columna usada en un check muestra la expresión; cancelar no cambia la fuente y aplicar no la reescribe", async ({ page }) => {
  await abrirModelo(page, "ColumnaExpresion", CON_EXPRESION);
  const renombrar = async () => {
    await elegirColumna(page, "clientes", "edad");
    await page.keyboard.press("F2");
    const campo = inspector(page).getByRole("textbox", { name: "Nuevo nombre de clientes.edad" });
    await campo.fill("anos");
    await campo.press("Enter");
  };
  await renombrar();
  const dialogo = page.getByRole("dialog", { name: "Renombrar clientes.edad → anos" });
  await expect(dialogo.getByTestId("expresiones-afectadas")).toContainText("Estas expresiones usan el nombre anterior y no se reescriben:");
  await expect(dialogo.getByTestId("expresiones-afectadas").getByRole("listitem")).toHaveText("clientes: edad > 0");
  await dialogo.getByRole("button", { name: "Cancelar" }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("edad integer [check: `edad > 0`]");

  await renombrar();
  await dialogo.getByRole("button", { name: "Aplicar 1 cambio", exact: true }).click();
  await expect(dialogo).toBeHidden();
  await expect(editor(page)).toContainText("anos integer [check: `edad > 0`]");
});

// 006 · UI-TEST-120 (RF-054f): la geometría de Go es la de la pantalla: cabecera de
// 32 unidades, filas de 24 y ninguna fila fuera de la tarjeta.
test("UI-TEST-120: la tarjeta mide lo que calcula Go y no corta ningún campo", async ({ page }) => {
  await abrirModelo(page, "Geometria", VENTAS);
  const medidas = () =>
    nodo(page, "pedidos").locator(".nodo--tarjeta").evaluate((n) => {
      const tarjeta = n as HTMLElement;
      const filas = [...tarjeta.querySelectorAll<HTMLElement>("[data-columna]")];
      const ultima = filas.at(-1);
      return { alto: tarjeta.offsetHeight, filas: filas.map((f) => f.offsetHeight), inicio: (filas[0]?.offsetTop ?? 0) - tarjeta.offsetTop, final: (ultima?.offsetTop ?? 0) - tarjeta.offsetTop + (ultima?.offsetHeight ?? 0) };
    });
  await expect.poll(medidas).toEqual({ alto: 80, filas: [24, 24], inicio: 32, final: 80 });
});

const ASPECTO = `Table venta_pedidos {
  id integer [pk]
  una_columna_con_un_nombre_larguisimo_que_no_cabe_en_la_tarjeta varchar(120)
}

Table venta_lineas {
  id integer [pk]
}

Table propia [headercolor: #FF8800] {
  id integer [pk]
}

Table suelta {
  id integer [pk]
}

Table stock_a {
  id integer [pk]
}

TableGroup almacen {
  stock_a
}
`;

// 006 · UI-TEST-121 (RF-054e) y UI-TEST-122 (RF-054f) con el Go real.
test("UI-TEST-121 y UI-TEST-122: colores por grupo, área y fuente, y nombres largos abreviados y completos al pasar el puntero", async ({ page }) => {
  await abrirModelo(page, "Aspecto", ASPECTO);
  const color = (t: string) => nodo(page, t).locator(".nodo--tarjeta");
  await expect(color("venta_pedidos")).toHaveAttribute("data-color", /^cat-[0-7]$/);
  const area = (await color("venta_pedidos").getAttribute("data-color"))!;
  await expect(color("venta_lineas")).toHaveAttribute("data-color", area);
  await expect(color("propia")).toHaveAttribute("data-color", /^#/);
  await expect(color("suelta")).toHaveAttribute("data-color", "neutro");
  const zona = nodo(page, "almacen").locator(".nodo--zona");
  await expect(zona).toHaveAttribute("data-color", /^cat-[0-7]$/);
  await expect(color("stock_a")).toHaveAttribute("data-color", (await zona.getAttribute("data-color"))!);

  const larga = fila(page, "venta_pedidos", "una_columna_con_un_nombre_larguisimo_que_no_cabe_en_la_tarjeta");
  // El tipo depende del nivel que toque según el zoom; el nombre completo, no.
  await expect(larga).toHaveAttribute("title", /^una_columna_con_un_nombre_larguisimo_que_no_cabe_en_la_tarjeta, .*texto/);
  expect(await larga.evaluate((f) => (f as HTMLElement).offsetHeight)).toBe(24);
  expect(await larga.locator(".nodo__nombre").evaluate((n) => n.scrollWidth > n.clientWidth)).toBe(true);
});
