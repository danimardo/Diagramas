// 005 · UI-TEST-029 a 034 y escenario 5 contra la server build con el Go real
// (T014). El dibujo es @xyflow/svelte (R-010, provisional). Lo que exige una
// ventana nativa (escenario 7 con dos monitores y 8 con Narrador) no se puede
// probar en navegador: en UI-TEST-032 la segunda ventana es otra página con la
// misma dirección que abre el escritorio, y Go lleva el mismo estado.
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

const REGLA = {
  formato: 1,
  estilos: {
    $visual: {
      reglas: [{ orden: 1, campo: "tipo", valor: "tabla", estilo: "azul" }],
      estilos: [{ id: "azul", nombre: "Azul", propiedades: { borde: "token:cat-0" } }],
    },
  },
};

async function abrirLienzo(page: Page, nombre: string, ajustar?: (documento: string) => void) {
  const p = copiaProyecto(nombre);
  ajustar?.(p.documento);
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, nombre, { escritura: true });
  await abrirDocumento(page, nombre);
  await expect(editor(page)).toBeVisible();
  await expect(page.locator("[data-motor='xyflow']")).toBeVisible({ timeout: 15_000 });
  await expect(page.locator(".svelte-flow__node").first()).toBeVisible();
  return p;
}

const nodo = (page: Page, texto: string) => page.locator(".svelte-flow__node").filter({ hasText: texto }).first();
const transformaciones = (page: Page) => page.locator(".svelte-flow__node").evaluateAll((ns) => ns.map((n) => `${n.getAttribute("data-id")}=${(n as HTMLElement).style.transform}`).sort());

test("UI-TEST-029: el fondo es «ajuste manual», el borde «regla» y quitar el ajuste recupera el color de la regla", async ({ page }) => {
  // La regla define fondo y borde: el ajuste manual solo tapa el fondo.
  const regla = structuredClone(REGLA);
  Object.assign(regla.estilos.$visual.estilos[0]!.propiedades, { relleno: "token:cat-1" });
  await abrirLienzo(page, "EstiloOrigen", (doc) => writeFileSync(`${doc}.diagramas.json`, JSON.stringify(regla)));
  await nodo(page, "clientes").click();
  const inspector = page.locator("[data-region='UI-REG-008']");
  await expect(inspector.getByTestId("origen-borde")).toContainText("regla");
  await expect(inspector.getByTestId("origen-relleno")).toContainText("regla");
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("token:cat-1");
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#3A6FB5");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("ajuste manual");
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("#3A6FB5");
  await expect(inspector.getByTestId("origen-borde")).toContainText("regla");
  await inspector.getByRole("button", { name: "Quitar ajuste" }).click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("regla");
  await expect(inspector.getByTestId("origen-relleno")).not.toContainText("ajuste manual");
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("token:cat-1");
});

test("UI-TEST-030: un color sin contraste se rechaza con explicación y la fuente no cambia byte a byte", async ({ page }) => {
  const p = await abrirLienzo(page, "EstiloContraste");
  const antes = readFileSync(p.documento);
  await nodo(page, "pedidos").click();
  const inspector = page.locator("[data-region='UI-REG-008']");
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#FEFEFE");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByRole("alert")).toContainText(/Color rechazado: contraste \d+\.\d+:1 en el tema \w+; se exige al menos 3:1\./);
  await expect(inspector.getByTestId("origen-relleno")).not.toContainText("ajuste manual");
  // Un color válido sí se aplica, y la fuente sigue intacta.
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#3A6FB5");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByTestId("origen-relleno")).toContainText("ajuste manual");
  expect(readFileSync(p.documento).equals(antes)).toBe(true);
});

// Cuatro tablas: dos se fijan y las otras dos quedan libres para recolocarse.
const CUATRO = `Table clientes {
  id integer [pk]
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}

Table lineas {
  id integer [pk]
  pedido_id integer [ref: > pedidos.id]
}

Table productos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}
`;

// Las libres empiezan encima de las que se fijan: toda reorganización tiene que moverlas.
// Las posiciones van en el complemento para que la escena no dependa del ritmo de las pulsaciones.
const SOLAPADAS = {
  formato: 1,
  posiciones: {
    "tabla:public.clientes": { x: 0, y: 0 },
    "tabla:public.pedidos": { x: 320, y: 0 },
    "tabla:public.lineas": { x: 16, y: 16 },
    "tabla:public.productos": { x: 336, y: 16 },
  },
};

test("UI-TEST-031 y escenario 5: con dos tablas fijadas, Reorganizar · Inteligente no las mueve y un Ctrl+Z lo devuelve todo", async ({ page }) => {
  await abrirLienzo(page, "Reorganizar", (doc) => {
    writeFileSync(doc, CUATRO);
    writeFileSync(`${doc}.diagramas.json`, JSON.stringify(SOLAPADAS));
  });
  await expect(page.locator(".svelte-flow__node")).toHaveCount(4);
  const posicion = async (tabla: string) => nodo(page, tabla).evaluate((n) => (n as HTMLElement).style.transform);
  await expect.poll(() => posicion("lineas")).toBe("translate(16px, 16px)");
  for (const tabla of ["clientes", "pedidos"]) {
    await nodo(page, tabla).click({ position: { x: 4, y: 4 } });
    await page.getByRole("button", { name: "Fijar" }).click();
    await expect(nodo(page, tabla).locator("[data-fijado]")).toHaveCount(1);
  }
  const antes = await transformaciones(page);
  const fijadas = [await posicion("clientes"), await posicion("pedidos")];

  // Automática (escenario 5) e Inteligente: las fijadas no se mueven, algo libre sí y un solo Ctrl+Z lo devuelve todo.
  for (const opcion of ["Automática · todo el diagrama", "Inteligente · todo el diagrama"]) {
    await page.getByRole("button", { name: "Reorganizar" }).click();
    await page.getByRole("menuitem", { name: opcion }).click();
    await expect(page.locator("[data-estado='UI-REG-013']")).toHaveText("Reorganizado · Ctrl+Z para deshacer");
    await expect.poll(() => transformaciones(page), opcion).not.toEqual(antes);
    expect([await posicion("clientes"), await posicion("pedidos")]).toEqual(fijadas);
    await nodo(page, "clientes").click({ position: { x: 4, y: 4 } });
    await page.keyboard.press("Control+z");
    await expect.poll(() => transformaciones(page)).toEqual(antes);
  }
});

// Abre el menú que tiene el foco y elige una opción solo con Intro y las flechas.
async function elegirConTeclado(page: Page, nombre: string) {
  await page.keyboard.press("Enter");
  const opcion = page.getByRole("menuitem", { name: nombre });
  await expect(page.getByRole("menuitem").first()).toBeFocused();
  for (let i = await page.getByRole("menuitem").count(); i > 0 && !(await opcion.evaluate((e) => e === document.activeElement)); i--) await page.keyboard.press("ArrowDown");
  await expect(opcion).toBeFocused();
  await page.keyboard.press("Enter");
}

test("UI-TEST-032: solo con teclado se divide el área, se restablece la distribución y el lienzo pasa a otra ventana y vuelve", async ({ page, context }) => {
  await abrirLienzo(page, "Paneles");
  const codigo = page.locator("[data-panel][data-vistas='codigo']");
  const lienzo = page.locator("[data-panel][data-vistas='lienzo']");
  // Inicial: el lienzo debajo del código.
  const c0 = (await codigo.boundingBox())!;
  const l0 = (await lienzo.boundingBox())!;
  expect(l0.y).toBeGreaterThan(c0.y + c0.height - 2);

  const menu = page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" });
  await menu.focus();
  await elegirConTeclado(page, "Dividir a la derecha");
  const c1 = (await codigo.boundingBox())!;
  const l1 = (await lienzo.boundingBox())!;
  expect(l1.x).toBeGreaterThan(c1.x + c1.width - 2);

  await menu.focus();
  await elegirConTeclado(page, "Mover el lienzo a una ventana nueva");
  await expect(page.getByText("El lienzo está en otra ventana.")).toBeVisible();
  await expect(lienzo).toHaveCount(0);

  const otra = await context.newPage();
  await otra.goto("/?ventana=lienzo");
  await expect(otra.locator("[data-ventana='lienzo'] .svelte-flow__node").first()).toBeVisible({ timeout: 15_000 });
  // La selección viaja en los dos sentidos: lienzo → inspector y estructura → lienzo.
  await nodo(otra, "clientes").click();
  await expect(page.locator("[data-region='UI-REG-008']").getByTestId("origen-relleno")).toBeVisible();
  // Un cambio de estilo hecho aquí se ve en la otra ventana.
  const inspector = page.locator("[data-region='UI-REG-008']");
  await inspector.getByRole("textbox", { name: "Valor libre para Fondo" }).fill("#3A6FB5");
  await inspector.getByRole("button", { name: "Aplicar" }).first().click();
  await expect(inspector.getByTestId("valor-relleno")).toHaveText("#3A6FB5");
  await expect.poll(() => nodo(otra, "clientes").evaluate((n) => n.innerHTML + n.outerHTML)).toMatch(/3a6fb5|58, 111, 181/i);
  // Editar el texto redibuja el lienzo de la otra ventana.
  const antes = await otra.locator(".svelte-flow__node").count();
  await editor(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.insertText("\nTable nueva_aqui {\n  id integer [pk]\n}\n");
  await expect(otra.locator(".svelte-flow__node")).toHaveCount(antes + 1);

  await otra.getByRole("button", { name: "Volver a la ventana principal" }).focus();
  await otra.keyboard.press("Enter");
  await expect(lienzo).toBeVisible();
  await expect(page.getByText("El lienzo está en otra ventana.")).toHaveCount(0);
  await otra.close();

  await menu.focus();
  await elegirConTeclado(page, "Restablecer distribución inicial");
  const c2 = (await codigo.boundingBox())!;
  const l2 = (await lienzo.boundingBox())!;
  expect(l2.y).toBeGreaterThan(c2.y + c2.height - 2);
});

function dbml50(): string {
  let s = "";
  for (let i = 0; i < 50; i++) s += `Table t${String(i).padStart(2, "0")} {\n  id integer [pk]\n${i > 0 ? `  padre_id integer [ref: > t${String(i - 1).padStart(2, "0")}.id]\n` : ""}}\n\n`;
  return s;
}

test("RF-017: el código y el lienzo se unen en pestañas y arrastrar una a un borde divide el área", async ({ page }) => {
  await abrirLienzo(page, "Arrastre");
  const menu = page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" });
  await menu.click();
  await page.getByRole("menuitem", { name: "Unir código y lienzo en pestañas" }).click();
  const junto = page.locator("[data-panel][data-vistas='codigo,lienzo']");
  await expect(junto).toBeVisible();
  const pestana = junto.getByRole("tab", { name: "Lienzo" });
  const caja = (await junto.boundingBox())!;

  // Escape cancela el arrastre.
  await pestana.hover();
  await page.mouse.down();
  await page.mouse.move(caja.x + caja.width - 40, caja.y + caja.height / 2, { steps: 5 });
  await expect(page.locator("[data-zona='derecha']")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.locator("[data-zona]")).toHaveCount(0);
  await page.mouse.up();
  await expect(junto).toBeVisible();

  await pestana.hover();
  await page.mouse.down();
  await page.mouse.move(caja.x + 40, caja.y + caja.height / 2, { steps: 5 });
  await expect(page.locator("[data-zona='izquierda']")).toBeVisible();
  await page.mouse.up();
  const l = (await page.locator("[data-panel][data-vistas='lienzo']").boundingBox())!;
  const c = (await page.locator("[data-panel][data-vistas='codigo']").boundingBox())!;
  expect(c.x).toBeGreaterThan(l.x + l.width - 2);
});

test("UI-TEST-033: en Estructura, solo con teclado, se recorren 50 tablas, se llega a una relación, se leen extremos y cardinalidad y el lienzo la destaca", async ({ page }) => {
  await abrirLienzo(page, "Estructura", (doc) => writeFileSync(doc, dbml50()));
  await expect(page.locator(".svelte-flow__node")).toHaveCount(50, { timeout: 20_000 });
  await page.getByRole("button", { name: "Estructura del diagrama" }).focus();
  await page.keyboard.press("Enter");
  const arbol = page.getByRole("tree", { name: "Estructura del diagrama" });
  await expect(arbol.getByRole("treeitem", { level: 1 }).first()).toBeVisible();
  // Se entra en el árbol con Tab, sin ratón.
  const enArbol = () => page.evaluate(() => document.activeElement?.getAttribute("role") === "treeitem");
  for (let i = 0; i < 40 && !(await enArbol()); i++) await page.keyboard.press("Tab");
  const enfocada = page.locator("[role='treeitem']:focus");
  await expect(enfocada).toHaveAccessibleName(/t00/);
  for (let i = 1; i < 50; i++) {
    await page.keyboard.press("ArrowDown");
    await expect(enfocada).toHaveAccessibleName(new RegExp(`t${String(i).padStart(2, "0")}`));
    await expect(enfocada).toHaveAttribute("aria-level", "1");
  }
  // En la última (t49): abrir y bajar a su relación.
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowRight");
  // Primero las columnas y después las relaciones (005 RF-105a): Fin llega a la última.
  await expect(enfocada).toHaveAccessibleName(/^columna /);
  await page.keyboard.press("End");
  const relacion = arbol.getByRole("treeitem", { level: 2, name: /→/ });
  await expect(relacion).toBeFocused();
  await expect(relacion).toHaveAccessibleName(/padre_id → .*id, muchos a uno$/);
  await page.keyboard.press("Enter");
  await expect(relacion).toHaveAttribute("aria-selected", "true");
  await expect(page.locator(".svelte-flow__edge.selected")).toHaveCount(1);
});

test("UI-TEST-034: el minimapa muestra el área visible y la desplaza con las flechas", async ({ page }) => {
  await abrirLienzo(page, "Minimapa");
  await page.getByRole("button", { name: "Minimapa" }).focus();
  await page.keyboard.press("Enter");
  const minimapa = page.getByTestId("minimapa");
  await expect(minimapa).toBeVisible();
  const mascara = minimapa.locator(".svelte-flow__minimap-mask");
  await expect(mascara).toBeVisible();
  const vista = () =>
    page.locator(".svelte-flow__viewport").evaluate((e) => {
      const m = new DOMMatrixReadOnly(getComputedStyle(e).transform);
      return { x: m.m41, y: m.m42 };
    });
  await minimapa.focus();
  // La vista se mueve hacia la flecha: el contenido se desplaza en sentido contrario.
  for (const [tecla, eje, signo] of [["ArrowRight", "x", -1], ["ArrowLeft", "x", 1], ["ArrowDown", "y", -1], ["ArrowUp", "y", 1]] as const) {
    const antes = await vista();
    const areaAntes = await mascara.getAttribute("d");
    await page.keyboard.press(tecla);
    await expect.poll(async () => ((await vista())[eje] - antes[eje]) * signo).toBeGreaterThan(5);
    await expect.poll(() => mascara.getAttribute("d")).not.toBe(areaAntes);
  }
});

test("RF-107: mover deprisa con Mayús+flechas no pierde pasos; arrastrar, deshacer y la recarga desde otra ventana siguen bien", async ({ page, context }) => {
  test.setTimeout(90_000);
  const p = await abrirLienzo(page, "MoverDeprisa", (doc) => {
    writeFileSync(doc, CUATRO);
    writeFileSync(`${doc}.diagramas.json`, JSON.stringify({ formato: 1, posiciones: { ...SOLAPADAS.posiciones, "tabla:public.lineas": { x: 0, y: 400 } } }));
  });
  const posicion = () => nodo(page, "lineas").evaluate((n) => (n as HTMLElement).style.transform);
  await expect.poll(posicion).toBe("translate(0px, 400px)");
  await nodo(page, "lineas").click({ position: { x: 4, y: 4 } });
  // Lo que Go ha confirmado: el complemento en disco.
  const guardada = () => (JSON.parse(readFileSync(`${p.documento}.diagramas.json`, "utf8")) as typeof SOLAPADAS).posiciones["tabla:public.lineas"];
  for (let ronda = 1; ronda <= 3; ronda++) {
    for (let i = 0; i < 8; i++) await page.keyboard.press("Shift+ArrowDown");
    const y = 400 + ronda * 640;
    // Ocho escrituras en cola: con la máquina cargada superan los 5 s por omisión.
    await expect.poll(() => guardada().y, { timeout: 30_000 }).toBe(y);
    await expect.poll(posicion).toBe(`translate(0px, ${y}px)`);
  }

  // Los movimientos seguidos son un solo paso de deshacer.
  await page.keyboard.press("Control+z");
  await expect.poll(posicion).toBe("translate(0px, 400px)");

  const caja = (await nodo(page, "lineas").boundingBox())!;
  await page.mouse.move(caja.x + 8, caja.y + 8);
  await page.mouse.down();
  await page.mouse.move(caja.x + 108, caja.y + 58, { steps: 5 });
  await page.mouse.up();
  await expect.poll(posicion).not.toBe("translate(0px, 400px)");
  const arrastrada = await posicion();
  expect((await nodo(page, "lineas").boundingBox())!.width, "arrastrar mueve, no redimensiona").toBeCloseTo(caja.width, 0);
  // El navegador redondea los decimales del transform.
  const [vx = 0, vy = 0] = arrastrada.match(/-?[\d.]+/g)!.map(Number);
  await expect.poll(() => Math.abs(guardada().x - vx) + Math.abs(guardada().y - vy)).toBeLessThan(0.01);

  // Ráfaga en otra ventana: la principal recibe el cambio y muestra lo mismo al volver.
  const menu = page.getByRole("toolbar", { name: "Distribución" }).getByRole("button", { name: "Distribución" });
  await menu.click();
  await page.getByRole("menuitem", { name: "Mover el lienzo a una ventana nueva" }).click();
  await expect(page.getByText("El lienzo está en otra ventana.")).toBeVisible();
  const otra = await context.newPage();
  await otra.goto("/?ventana=lienzo");
  const alli = () => nodo(otra, "lineas").evaluate((n) => (n as HTMLElement).style.transform);
  await expect.poll(alli).toBe(arrastrada);
  await nodo(otra, "lineas").click({ position: { x: 4, y: 4 } });
  const antes = guardada().y;
  for (let i = 0; i < 8; i++) await otra.keyboard.press("Shift+ArrowDown");
  await expect.poll(() => Math.abs(guardada().y - antes - 640), { timeout: 30_000 }).toBeLessThan(0.01);
  const movida = await alli();
  expect(movida).not.toBe(arrastrada);
  await otra.getByRole("button", { name: "Volver a la ventana principal" }).click();
  await otra.close();
  await expect(page.locator(".svelte-flow__node")).toHaveCount(4, { timeout: 15_000 });
  await expect.poll(posicion).toBe(movida);
});

test("RF-107: una recarga del complemento que llega tarde no deshace en pantalla un movimiento ya guardado", async ({ page }) => {
  const p = await abrirLienzo(page, "RecargaTardia", (doc) => {
    writeFileSync(doc, CUATRO);
    writeFileSync(`${doc}.diagramas.json`, JSON.stringify({ formato: 1, posiciones: { ...SOLAPADAS.posiciones, "tabla:public.lineas": { x: 0, y: 400 } } }));
  });
  const posicion = () => nodo(page, "lineas").evaluate((n) => (n as HTMLElement).style.transform);
  await expect.poll(posicion).toBe("translate(0px, 400px)");

  // Se retienen las respuestas de ComplementoService.Obtener (con lo que Go tenía al pedirlas).
  const OBTENER = '"methodID":1201593746';
  let retener = true;
  let soltar = () => {};
  const puerta = new Promise<void>((s) => (soltar = s));
  const retenidas: Promise<void>[] = [];
  await page.route("**/wails/runtime*", async (ruta) => {
    if (!retener || !(ruta.request().postData() ?? "").replace(/\s/g, "").includes(OBTENER)) return ruta.continue();
    const respuesta = await ruta.fetch();
    const entregada = puerta.then(() => ruta.fulfill({ response: respuesta }));
    retenidas.push(entregada);
    await entregada;
  });

  // Una escena nueva (cambio en el texto) recarga el complemento.
  await editor(page).locator(".cm-line").first().click();
  await page.keyboard.press("Home");
  await page.keyboard.type("Table extra {\n  id int\n}\n");
  await expect(nodo(page, "extra")).toBeVisible({ timeout: 15_000 });
  await expect.poll(() => retenidas.length).toBeGreaterThan(0);
  retener = false;

  await nodo(page, "lineas").click({ position: { x: 4, y: 4 } });
  await page.keyboard.press("Shift+ArrowDown");
  await expect.poll(() => (JSON.parse(readFileSync(`${p.documento}.diagramas.json`, "utf8")) as typeof SOLAPADAS).posiciones["tabla:public.lineas"].y).toBe(480);
  await expect.poll(posicion).toBe("translate(0px, 480px)");

  soltar();
  await Promise.all(retenidas);
  await page.evaluate(() => new Promise((s) => requestAnimationFrame(() => requestAnimationFrame(s))));
  expect(await posicion()).toBe("translate(0px, 480px)");
});

test("RF-107: si las posiciones guardadas tardan en llegar, el lienzo encuadra esas y no las automáticas", async ({ page }) => {
  // Con el complemento retrasado, el encuadre inicial no puede hacerse con las posiciones de la escena.
  const OBTENER = '"methodID":1201593746';
  await page.route("**/wails/runtime*", async (ruta) => {
    if (!(ruta.request().postData() ?? "").replace(/\s/g, "").includes(OBTENER)) return ruta.continue();
    const respuesta = await ruta.fetch();
    await new Promise((s) => setTimeout(s, 2000));
    await ruta.fulfill({ response: respuesta });
  });
  const p = copiaProyecto("EncuadreTardio");
  writeFileSync(p.documento, CUATRO);
  writeFileSync(`${p.documento}.diagramas.json`, JSON.stringify({ formato: 1, posiciones: { ...SOLAPADAS.posiciones, "tabla:public.lineas": { x: 0, y: 400 } } }));
  await abrirCarpeta(page, p.carpeta);
  await conceder(page, "EncuadreTardio", { escritura: true });
  await abrirDocumento(page, "EncuadreTardio");
  await expect.poll(() => nodo(page, "lineas").evaluate((n) => (n as HTMLElement).style.transform), { timeout: 15_000 }).toBe("translate(0px, 400px)");
  await expect(nodo(page, "lineas")).toBeInViewport({ ratio: 0.99 });
});
