// T040 · UI-TEST-001 a UI-TEST-006 de specs/001-infraestructura/ui-spec.md contra
// la server build. Es una prueba de navegador: no sustituye a los recorridos
// nativos de T041 (ventana Wails, Narrador, ajustes reales de Windows).
import { expect, test } from "@playwright/test";
import { abrir, abrirPreferencias, categoria, elegir, fijarSistema, restablecer } from "./ayuda";

test.beforeEach(async ({ page }) => {
  await restablecer(page);
});

test("T049: sin el secreto de la ejecución el servidor responde 403", async ({ playwright, baseURL }) => {
  const sinCookie = await playwright.request.newContext({ baseURL: baseURL! });
  expect((await sinCookie.get("/")).status()).toBe(403);
  expect((await sinCookie.get("/?secreto=otro")).status()).toBe(403);
  const otroOrigen = await playwright.request.newContext({
    baseURL: baseURL!,
    extraHTTPHeaders: { Origin: "http://evil.example" },
  });
  expect((await otroOrigen.get(`/?secreto=${process.env.DIAGRAMAS_SECRETO}`)).status()).toBe(403);
  await sinCookie.dispose();
  await otroOrigen.dispose();
});

test("UI-TEST-001: con Sistema, el tema de Windows cambia la ventana sin perder texto ni foco", async ({ page }) => {
  await abrirPreferencias(page);
  const buscador = page.getByRole("searchbox");
  await buscador.fill("tem");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");

  fijarSistema({ tema: "oscuro" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(buscador).toBeFocused();
  await expect(buscador).toHaveValue("tem");

  // Con Claro elegido, Windows ya no manda.
  await buscador.fill("");
  await categoria(page, "Apariencia");
  await elegir(page, "Claro");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
});

test("UI-TEST-002: sin transparencia en Windows o con Sin efectos, los paneles pasan a opacos", async ({ page }) => {
  const panel = page.locator("[data-region='UI-REG-003']");
  const alfa = () =>
    panel.evaluate((el) => {
      // Edge devuelve rgb(), rgba() o color(srgb r g b / a) según el origen del color.
      const c = getComputedStyle(el).backgroundColor;
      const barra = /\/\s*([\d.]+)\s*\)$/.exec(c);
      if (barra) return Number(barra[1]);
      const rgba = /^rgba\([^,]+,[^,]+,[^,]+,\s*([\d.]+)\)$/.exec(c);
      return rgba ? Number(rgba[1]) : 1;
    });
  // Si el propio Windows del equipo de prueba ya pide reducir la transparencia,
  // el navegador lo comunica y el vidrio es opaco desde el principio (RF-093).
  const windowsReduce = await page.evaluate(() => matchMedia("(prefers-reduced-transparency: reduce)").matches);
  if (windowsReduce) {
    test.info().annotations.push({ type: "limitación", description: "Windows del equipo con transparencia desactivada: no se observa el vidrio translúcido." });
    expect(await alfa()).toBe(1);
  } else {
    expect(await alfa()).toBeLessThan(1);
  }

  fijarSistema({ transparencia: false });
  await expect(page.locator("html")).toHaveAttribute("data-effects", "lite");
  expect(await alfa()).toBe(1);
  await expect(page.getByRole("button", { name: "Explorador" })).toBeEnabled();

  fijarSistema({});
  await expect(page.locator("html")).not.toHaveAttribute("data-effects", /.+/);
  await abrirPreferencias(page);
  await categoria(page, "Apariencia");
  await elegir(page, "Sin efectos");
  await expect(page.locator("html")).toHaveAttribute("data-effects", "off");
  await expect(page.locator("html")).toHaveAttribute("data-motion", "off");
  expect(await alfa()).toBe(1);
});

test("UI-TEST-003: Tab y F6 recorren la ventana con foco visible y nombre accesible", async ({ page }) => {
  await abrirPreferencias(page);
  const revisar = async () => {
    const info = await page.evaluate(() => {
      const el = document.activeElement as HTMLElement | null;
      if (!el || el === document.body) return { fuera: true, nombre: true, contorno: true };
      // Los controles personalizados dibujan el anillo en el elemento contiguo.
      const marca = (x: Element | null) => {
        if (!x) return false;
        const s = getComputedStyle(x);
        return (s.outlineStyle !== "none" && s.outlineWidth !== "0px") || s.boxShadow !== "none";
      };
      const etiquetado = el.getAttribute("aria-label") || el.getAttribute("aria-labelledby") || (el as HTMLInputElement).labels?.length;
      const nombre = etiquetado || el.textContent?.trim() || el.getAttribute("title");
      return { nombre: Boolean(nombre), contorno: marca(el) || marca(el.nextElementSibling) || marca(el.parentElement) };
    });
    // Al salir del último control, el navegador deja el foco en el documento
    // antes de volver al primero; en la ventana nativa no ocurre.
    if ("fuera" in info) return;
    expect(info!.nombre, "tiene nombre accesible").toBe(true);
    expect(info!.contorno, "el foco es visible").toBe(true);
  };

  for (let i = 0; i < 8; i++) {
    await page.keyboard.press("Tab");
    await revisar();
  }

  const regiones: string[] = [];
  for (let i = 0; i < 5; i++) {
    await page.keyboard.press("F6");
    await revisar();
    regiones.push(await page.evaluate(() => document.activeElement?.closest("[data-region]")?.getAttribute("data-region") ?? ""));
  }
  expect(new Set(regiones).size).toBeGreaterThanOrEqual(4);
  await page.keyboard.press("Shift+F6");
  await revisar();

  // Cambiar de ventana y volver: el foco sigue donde estaba.
  const antes = await page.evaluate(() => document.activeElement?.outerHTML);
  await page.evaluate(() => {
    (document.activeElement as HTMLElement | null)?.blur();
    window.dispatchEvent(new FocusEvent("focus"));
  });
  expect(await page.evaluate(() => document.activeElement?.outerHTML)).toBe(antes);
});

test("UI-TEST-004: cambiar a inglés traduce la interfaz y se conserva al volver a abrir", async ({ page }) => {
  await abrirPreferencias(page);
  // En 001 no hay documentos: el texto del buscador hace de contenido del
  // usuario, que no se traduce ni se pierde (el caso con documento es de 002).
  await page.locator("#pref-idioma").selectOption("en");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("tab", { name: "Preferences" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Explorer" })).toBeVisible();

  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  // Desde 002 la ventana arranca con Inicio (ui-spec 002, T1).
  await expect(page.getByRole("tab", { name: "Home", exact: true })).toBeVisible();
});

test("UI-TEST-005: la búsqueda encuentra ajustes con su categoría y un valor no admitido se rechaza", async ({ page }) => {
  await abrirPreferencias(page);
  await page.getByRole("searchbox").fill("transparencia");
  const tema = page.locator("[data-ajuste='efectos']");
  await expect(tema).toBeVisible();
  await expect(tema).toContainText("Apariencia");
  await expect(page.locator("[data-ajuste='idioma']")).toBeHidden();

  await page.getByRole("searchbox").fill("");
  // Valor ajeno al catálogo inyectado en el selector: el frontend lo rechaza
  // con el mismo código que Go y conserva el anterior.
  const idioma = page.locator("#pref-idioma");
  await idioma.evaluate((sel: HTMLSelectElement) => sel.add(new Option("Deutsch", "de")));
  await idioma.selectOption("de");
  await expect(page.getByRole("alert")).toContainText("no está admitido");
  await expect(page.locator("html")).toHaveAttribute("lang", "es");
  await page.reload();
  await abrirPreferencias(page);
  await expect(page.locator("#pref-idioma")).toHaveValue("sistema");
});

test("UI-TEST-006: los tokens aplicados en ambos temas son los del sistema de diseño", async ({ page }) => {
  // El contraste de cada par se comprueba en Vitest (design-system/tests/contraste.test.ts);
  // aquí se comprueba que la ventana real usa esos tokens en los dos temas.
  const fondo = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  expect(await fondo()).toBe("rgb(246, 245, 243)");
  fijarSistema({ tema: "oscuro" });
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  expect(await fondo()).toBe("rgb(18, 20, 23)");
});

test("la barra de estado muestra la depuración activa antes de 1.0.0", async ({ page }) => {
  await abrir(page);
  await expect(page.locator("[data-indicador='depuracion']")).toBeVisible();
});

test("014 RF-059e: las notificaciones del sistema se ajustan por importancia y se conservan", async ({ page }) => {
  await abrirPreferencias(page);
  await categoria(page, "Notificaciones");
  const alta = page.getByRole("switch", { name: "Avisos de importancia alta en el sistema" });
  const informativa = page.getByRole("switch", { name: "Avisos de importancia informativa en el sistema" });
  await expect(alta).toBeChecked();
  await expect(informativa).not.toBeChecked();

  await page.locator("[data-ajuste='notificarAlta'] label").first().click();
  await expect(alta).not.toBeChecked();
  await page.reload();
  await abrirPreferencias(page);
  await categoria(page, "Notificaciones");
  await expect(alta).not.toBeChecked();

  // Deja el valor inicial para el resto de las pruebas.
  await page.locator("[data-ajuste='notificarAlta'] label").first().click();
  await expect(alta).toBeChecked();
});
