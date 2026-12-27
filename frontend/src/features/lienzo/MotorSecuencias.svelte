<script lang="ts">
  // 005 · Motor de dibujo de secuencias sobre konva (canvas). Las secuencias
  // tienen disposición propia (participantes en fila, mensajes en el orden del
  // texto): no se mueven elementos libremente (`admiteMover = false`, sin
  // alinear ni distribuir). Sí se ajustan la separación y la anchura de los
  // participantes (010 T022): arrastrando la cabecera o su asa, o con las
  // flechas (Alt para la anchura), sin reordenar.
  import type Konva from "konva";
  import { onDestroy, onMount, untrack } from "svelte";
  import { CAPA_MENSAJES, capaDe, ensancharParticipantes, estiloMensaje, formaDe, partesDeFragmento, rotuloDe, seCruzan, separarParticipante, type Extension } from "./secuencia";
  import { ajustarACuadricula, limitesDe, PASO_CUADRICULA } from "./geometria";
  import { claveDeSecuencia, destacar } from "./destacado";
  import { enteros, type Punto } from "./recuadro";
  import { mismaVista, seVeBastante, vistaAjustada } from "./encuadre";
  import type { PropsMotor } from "./motor";
  import type { Caja } from "./geometria";
  import { usarMemoriaVistas } from "./vista";
  import { usarTraductor } from "../../shared/i18n/index.svelte";
  import { colorCss } from "./campo";
  import { ICONOS, type NombreIcono } from "../../design-system/icons/catalog";
  import { trazosDeIcono } from "./icono-trazos";

  let { escena, cajas, estilos, fijados, seleccion, cuadricula, arrastre: modo, ajuste, editable, onMover, onRedimensionar }: PropsMotor = $props();
  const t = usarTraductor().t;
  /** Mano pura (Espacio): nada se arrastra ni se elige. */
  const mano = $derived(modo === "mano");
  // 002 RF-006 · Zoom y desplazamiento guardados de cada documento.
  const vistas = usarMemoriaVistas();
  let visto = "";
  // RF-135 · La vista encuadrada lo sigue estando mientras la persona no la mueva.
  let encuadrada: ReturnType<typeof vistaAjustada> | undefined;

  function recordar() {
    if (stage) vistas?.recordarLienzo(escena.documentoId, { x: stage.x(), y: stage.y(), zoom: stage.scaleX() });
  }
  /** Repone la vista guardada del documento; false si no tiene. */
  function reponer(): boolean {
    visto = escena.documentoId;
    encuadrada = undefined;
    const v = vistas?.vistaLienzo(visto);
    if (!v || !stage) return false;
    stage.scale({ x: v.zoom, y: v.zoom });
    stage.position({ x: v.x, y: v.y });
    // RF-135 · Si se ve menos del 10 %, el diagrama entero; se recuerda para la próxima vez.
    if (!seVeBastante(elementos(), v, { ancho: stage.width(), alto: stage.height() })) {
      encuadrar();
      recordar();
    }
    return true;
  }

  /** Todo lo que se dibuja: las cajas y el recorrido de los mensajes. */
  function extension(): Caja[] {
    const out: Caja[] = [];
    for (const e of escena.elementos) {
      const c = cajas.get(e.id);
      if (c) out.push(c);
    }
    for (const r of escena.relaciones) for (const p of r.puntos) out.push({ id: r.id, x: p.x, y: p.y, ancho: 1, alto: 1 });
    return out;
  }

  /** Lo que cuenta como elemento para RF-135: cada caja y cada mensaje. */
  function elementos(): Caja[] {
    const out: Caja[] = [];
    for (const e of escena.elementos) {
      const c = cajas.get(e.id);
      if (c) out.push(c);
    }
    for (const r of escena.relaciones) {
      if (r.puntos.length === 0) continue;
      const l = limitesDe(r.puntos.map((p) => ({ id: r.id, x: p.x, y: p.y, ancho: 1, alto: 1 })));
      out.push({ id: r.id, ...l });
    }
    return out;
  }

  /** Vista vigente en el DOM, para las pruebas de extremo a extremo. */
  function publicar() {
    if (stage) contenedor.dataset["vista"] = `${stage.x()},${stage.y()},${stage.scaleX()}`;
  }

  let contenedor: HTMLDivElement;
  let K: typeof Konva | undefined;
  let stage: Konva.Stage | undefined;
  let capa: Konva.Layer | undefined;
  // RF-138 · Lo destacado va en una capa aparte, sin redibujar la secuencia.
  let capaDestacado: Konva.Layer | undefined;
  let observador: ResizeObserver | undefined;
  let listo = $state(false);
  // El canvas no hereda CSS: los tokens se leen al dibujar y hay que repetirlo al cambiar de tema.
  let apariencia = $state(0);
  let tema: MutationObserver | undefined;
  let dibujados: { grupo: Konva.Group; ext: Extension }[] = [];

  function css(nombre: string, porOmision: string): string {
    return getComputedStyle(contenedor).getPropertyValue(nombre).trim() || porOmision;
  }
  function resolver(valor: string | undefined, porOmision: string): string {
    if (!valor) return porOmision;
    if (valor.startsWith("light-dark(")) {
      // El canvas no entiende light-dark(): lo resuelve el navegador.
      contenedor.style.color = valor;
      const c = getComputedStyle(contenedor).color;
      contenedor.style.color = "";
      return c;
    }
    const m = /^var\((--[a-z0-9-]+)\)$/.exec(valor);
    return m?.[1] ? css(m[1], porOmision) : valor;
  }

  function quitarDestacado() {
    if (!contenedor?.dataset["destacados"]) return;
    delete contenedor.dataset["destacados"];
    capaDestacado?.destroyChildren();
    capaDestacado?.batchDraw();
  }

  function alApuntar(objetivo: Konva.Node) {
    let n: Konva.Node | null = objetivo;
    while (n && !n.id()) n = n.getParent();
    quitarDestacado();
    if (!K || !capaDestacado || !n || mano) return;
    const d = destacar(
      claveDeSecuencia(n.id()),
      escena.relaciones.map((r) => ({ id: r.id, origen: r.origen, destino: r.destino })),
    );
    if (!d) return;
    const foco = css("--focus", "#2B5FA8");
    const marcados: string[] = [];
    for (const r of escena.relaciones) {
      if (!d.relaciones.has(r.id)) continue;
      const pts = puntosDe(r);
      if (pts.length < 2) continue;
      const { discontinuo } = estiloMensaje(r.estilo, pts);
      capaDestacado.add(new K.Line({ points: pts.flatMap((p) => [p.x, p.y]), stroke: foco, strokeWidth: 3.5, ...(discontinuo ? { dash: [6, 4] } : {}) }));
      marcados.push(r.id);
    }
    for (const e of escena.elementos) {
      const c = e.tipo.startsWith("participante-") && d.elementos.has(claveDeSecuencia(e.id)) ? cajas.get(e.id) : undefined;
      if (!c) continue;
      capaDestacado.add(new K.Rect({ x: c.x - 4, y: c.y - 4, width: c.ancho + 8, height: c.alto + 8, stroke: foco, strokeWidth: 2, dash: [6, 3], cornerRadius: 4 }));
      marcados.push(e.id);
    }
    contenedor.dataset["destacados"] = marcados.join(" ");
    capaDestacado.batchDraw();
  }

  function dibujar() {
    if (!K || !stage || !capa) return;
    quitarDestacado();
    capa.destroyChildren();
    dibujados = [];
    const sel = new Set(seleccion.ids);
    const colorRel = css("--border-strong", css("--border", "#6A6E76"));
    const foco = css("--focus", "#2B5FA8");
    const colorTexto = css("--text-primary", "#111");
    const suave = css("--text-secondary", colorTexto);
    const colorBorde = css("--border", "#999");
    const fondo = css("--surface-raised", "#fff");
    const orden = escena.elementos.map((e, i) => ({ e, i, capa: capaDe(e.tipo) })).sort((a, b) => a.capa - b.capa || a.i - b.i);
    const asas: { id: string; c: Caja }[] = [];
    let pendientes = true;
    for (const { e, capa: n } of orden) {
      if (pendientes && n > CAPA_MENSAJES) {
        dibujarMensajes(sel, colorRel, foco);
        pendientes = false;
      }
      const c = cajas.get(e.id);
      if (!c) continue;
      const est = estilos.get(e.id);
      const elegido = sel.has(e.id);
      const forma = formaDe(e.tipo);
      const rotulo = rotuloDe(e.tipo, e.etiqueta);
      // 007 RF-112a · Color de la escena; manda el que ponga la persona.
      const tono = e.color ? resolver(est?.acento ?? colorCss(e.color, e.colorOscuro), colorBorde) : undefined;
      // El tema también resuelve borde y texto: solo mandan los de la persona.
      const bordePropio = est?.borde === est?.acento ? est?.borde : undefined;
      const textoPropio = est?.texto === "var(--text-primary)" ? undefined : est?.texto;
      const trazo = elegido ? foco : resolver(tono ? bordePropio : est?.borde, tono ?? (forma === "linea" ? colorRel : colorBorde));
      const grosor = elegido ? 3 : (est?.grosor ?? (tono && forma === "bloque" ? 1.5 : 1));
      const tinta = resolver(textoPropio ?? est?.tinta, colorTexto);
      const participante = e.tipo.startsWith("participante-");
      const g = new K.Group({ x: c.x, y: c.y, id: e.id });
      if (forma === "linea") {
        g.add(new K.Line({ points: [0, 0, c.ancho, c.alto], stroke: trazo, strokeWidth: grosor, dash: [6, 4], hitStrokeWidth: 10, opacity: tono && !elegido ? 0.6 : 1 }));
      } else if (forma === "texto") {
        // El fondo separa el texto de las líneas de vida que cruza.
        g.add(new K.Rect({ width: c.ancho, height: c.alto, fill: resolver(est?.relleno, css("--surface-sunken", "#fff")), strokeEnabled: elegido, stroke: foco, strokeWidth: 2 }));
      } else {
        // Un contenedor solo se rellena si la persona le puso un color propio.
        const propio = est?.relleno && est.relleno !== "var(--surface-raised)";
        const relleno = forma === "contenedor" && !propio ? undefined : resolver(est?.relleno, fondo);
        g.add(new K.Rect({ width: c.ancho, height: c.alto, ...(relleno ? { fill: relleno } : {}), cornerRadius: 4 }));
        // El tinte va encima del fondo y el borde, encima del tinte.
        const fuerza = participante ? 0.13 : e.tipo === "activacion" ? 0.3 : forma === "contenedor" ? 0.07 : 0.16;
        if (tono && !propio) g.add(new K.Rect({ width: c.ancho, height: c.alto, fill: tono, opacity: fuerza, cornerRadius: 4, listening: false }));
        g.add(new K.Rect({ width: c.ancho, height: c.alto, stroke: trazo, strokeWidth: grosor, cornerRadius: 4, listening: false }));
      }
      if (rotulo && participante && e.icono && e.icono in ICONOS) {
        // Icono y nombre, juntos y centrados: solo si la fuente declara la clase.
        const nombre = new K.Text({ text: rotulo, fill: tinta, fontSize: 13, height: c.alto, verticalAlign: "middle" });
        const inicio = Math.max(4, (c.ancho - nombre.width() - 20) / 2);
        nombre.x(inicio + 20);
        for (const data of trazosDeIcono(ICONOS[e.icono as NombreIcono])) {
          g.add(new K.Path({ data, x: inicio, y: (c.alto - 14) / 2, scale: { x: 14 / 24, y: 14 / 24 }, stroke: (textoPropio ?? est?.tinta) ? tinta : trazo, strokeWidth: 2, lineCap: "round", lineJoin: "round", listening: false }));
        }
        g.add(nombre);
      } else if (partesDeFragmento(e.tipo, e.etiqueta)) {
        // 007 RF-112b · La palabra, en su pestaña de esquina; la condición, aparte.
        const { operador, condicion } = partesDeFragmento(e.tipo, e.etiqueta)!;
        const palabra = new K.Text({ text: operador, x: 8, y: 4, fill: tinta, fontSize: 13, fontStyle: "bold" });
        const ancho = palabra.width() + 20;
        const contorno = [0, 0, ancho, 0, ancho, 13, ancho - 7, 20, 0, 20];
        g.add(new K.Line({ points: contorno, closed: true, fill: fondo }));
        if (tono) g.add(new K.Line({ points: contorno, closed: true, fill: tono, opacity: 0.2, listening: false }));
        g.add(new K.Line({ points: contorno, closed: true, stroke: trazo, strokeWidth: grosor, listening: false }));
        g.add(palabra);
        if (condicion) g.add(new K.Text({ text: condicion, x: ancho + 8, y: 4, fill: textoPropio ?? est?.tinta ? tinta : suave, fontSize: 13 }));
      } else if (rotulo) {
        const centrado = forma === "bloque" || forma === "texto";
        g.add(
          new K.Text({
            text: rotulo,
            ...(centrado ? { width: c.ancho, height: c.alto, align: "center", verticalAlign: "middle" } : { x: 8, y: 5 }),
            // 007 RF-112b · La condición de una rama, en tono suave.
            fill: e.tipo === "rama" && !(textoPropio ?? est?.tinta) ? suave : tinta,
            fontSize: 13,
            // En un contenedor sin relleno, el rótulo es lo que se pulsa.
            listening: !centrado,
          }),
        );
      }
      g.on("click tap", (ev) => alElegir(e.id, ev.evt.ctrlKey || ev.evt.shiftKey));
      capa.add(g);
      dibujados.push({ grupo: g, ext: { x0: c.x, y0: c.y, x1: c.x + c.ancho, y1: c.y + c.alto } });
      if (e.tipo.startsWith("participante-") && editable && !fijados.has(e.id)) {
        arrastrable(g, (dx) => {
          const destino = cuadricula ? ajustarACuadricula(c.x + dx, cuadricula) : c.x + dx;
          const movs = separarParticipante(escena, cajas, e.id, destino - c.x, fijados);
          if (movs.length > 0) onMover(movs);
          return movs.length > 0;
        });
        if (elegido) asas.push({ id: e.id, c });
      }
    }
    if (pendientes) dibujarMensajes(sel, colorRel, foco);
    for (const { id, c } of asas) dibujarAsa(id, c, foco);
    recortar();
    const l = limitesDe(extension());
    contenedor.dataset["contenido"] = `${l.x},${l.y},${l.ancho},${l.alto}`;
    capa.batchDraw();
  }

  /** Arrastre solo horizontal; si no cambia nada, se repinta en su sitio. */
  function arrastrable(nodo: Konva.Node, alSoltar: (dx: number) => boolean) {
    const origen = nodo.x();
    nodo.draggable(true);
    nodo.dragBoundFunc(function (this: Konva.Node, p) {
      return { x: p.x, y: this.absolutePosition().y };
    });
    nodo.on("dragend", () => {
      if (!alSoltar(nodo.x() - origen)) dibujar();
    });
  }

  /** Asa de anchura en el borde derecho de la cabecera elegida; el centro no se mueve. */
  function dibujarAsa(id: string, c: Caja, color: string) {
    if (!K || !capa) return;
    const asa = new K.Rect({ x: c.x + c.ancho - 4, y: c.y, width: 8, height: c.alto, fill: color, hitStrokeWidth: 16, stroke: color, strokeWidth: 0, id: `asa:${id}` });
    arrastrable(asa, (dx) => {
      const rs = ensancharParticipantes(cajas, [id], 2 * (cuadricula ? ajustarACuadricula(dx, cuadricula) : dx), fijados);
      if (rs.length > 0) onRedimensionar(rs);
      return rs.length > 0;
    });
    capa.add(asa);
    dibujados.push({ grupo: asa as unknown as Konva.Group, ext: { x0: c.x + c.ancho - 12, y0: c.y, x1: c.x + c.ancho + 12, y1: c.y + c.alto } });
  }

  // Como en el resto del lienzo: flechas mueven (separación) y Alt+flechas
  // cambian el tamaño (anchura); 1 paso de cuadrícula y, con Mayús, 10.
  function alTeclear(e: KeyboardEvent) {
    const dx = e.key === "ArrowLeft" ? -1 : e.key === "ArrowRight" ? 1 : 0;
    if (!editable || !dx || e.ctrlKey) return;
    const ids = seleccion.ids.filter((id) => id.startsWith("participante:") && cajas.has(id));
    if (ids.length === 0) return;
    e.preventDefault();
    e.stopPropagation();
    const paso = dx * (cuadricula ?? PASO_CUADRICULA) * (e.shiftKey ? 10 : 1);
    if (e.altKey) {
      const rs = ensancharParticipantes(cajas, ids, paso, fijados);
      if (rs.length > 0) onRedimensionar(rs);
      return;
    }
    const primero = ids.reduce((a, b) => (cajas.get(b)!.x < cajas.get(a)!.x ? b : a));
    const movs = separarParticipante(escena, cajas, primero, paso, fijados);
    if (movs.length > 0) onMover(movs);
  }

  /** Oculta lo que queda fuera de la vista: el coste depende de lo visible, no del tamaño de la secuencia. */
  function recortar() {
    if (!stage) return;
    publicar();
    const z = stage.scaleX();
    const m = 20 / z; // trazos, puntas y rótulos sobresalen de su caja
    const vista = { x0: -stage.x() / z - m, y0: -stage.y() / z - m, x1: (stage.width() - stage.x()) / z + m, y1: (stage.height() - stage.y()) / z + m };
    for (const d of dibujados) {
      const v = seCruzan(d.ext, vista);
      if (d.grupo.visible() !== v) d.grupo.visible(v);
    }
  }


  function puntosDe(r: PropsMotor["escena"]["relaciones"][number]) {
    const a = cajas.get(r.origen);
    const b = cajas.get(r.destino);
    return r.puntos.length >= 2 ? r.puntos : a && b ? [a, b].map((c) => ({ x: c.x + c.ancho / 2, y: c.y + c.alto / 2 })) : [];
  }

  function dibujarMensajes(sel: ReadonlySet<string>, color: string, foco: string) {
    if (!K || !capa) return;
    for (const r of escena.relaciones) {
      const a = cajas.get(r.origen);
      const b = cajas.get(r.destino);
      const pts = r.puntos.length >= 2 ? r.puntos : a && b ? [a, b].map((c) => ({ x: c.x + c.ancho / 2, y: c.y + c.alto / 2 })) : [];
      if (pts.length < 2) continue;
      const elegido = sel.has(r.id);
      const stroke = elegido ? foco : color;
      const strokeWidth = elegido ? 3 : 1.5;
      const { discontinuo, puntas } = estiloMensaje(r.estilo, pts);
      const g = new K.Group({ id: r.id });
      g.add(new K.Line({ points: pts.flatMap((p) => [p.x, p.y]), stroke, strokeWidth, hitStrokeWidth: 10, ...(discontinuo ? { dash: [6, 4] } : {}) }));
      for (const p of puntas) g.add(new K.Line({ points: p.puntos, stroke, strokeWidth, ...(p.rellena ? { closed: true, fill: stroke } : {}), listening: false }));
      g.on("click tap", (ev) => alElegir(r.id, ev.evt.ctrlKey || ev.evt.shiftKey));
      capa.add(g);
      const xs = pts.map((p) => p.x);
      const ys = pts.map((p) => p.y);
      dibujados.push({ grupo: g, ext: { x0: Math.min(...xs), y0: Math.min(...ys), x1: Math.max(...xs), y1: Math.max(...ys) } });
    }
  }

  // RF-136 · Mayús + arrastrar en el fondo selecciona con recuadro. Konva ya
  // desplaza el escenario al arrastrar, así que el gesto se atiende antes de que llegue a él.
  let recuadro = $state<{ x: number; y: number; ancho: number; alto: number } | null>(null);
  let inicio: Punto | undefined;
  const puntoDe = (e: PointerEvent): Punto => {
    const r = contenedor.getBoundingClientRect();
    return { x: e.clientX - r.left, y: e.clientY - r.top };
  };
  function empezarRecuadro(e: PointerEvent) {
    if (!stage || mano || !e.shiftKey || e.button !== 0) return;
    const p = puntoDe(e);
    if (stage.getIntersection(p)) return;
    e.stopPropagation();
    e.preventDefault();
    contenedor.focus({ preventScroll: true });
    quitarDestacado();
    inicio = p;
    const mover = (m: PointerEvent) => {
      const q = puntoDe(m);
      recuadro = { x: Math.min(p.x, q.x), y: Math.min(p.y, q.y), ancho: Math.abs(q.x - p.x), alto: Math.abs(q.y - p.y) };
    };
    const soltar = (m: PointerEvent) => {
      window.removeEventListener("pointermove", mover, true);
      window.removeEventListener("pointerup", soltar, true);
      recuadro = null;
      const desde = inicio;
      inicio = undefined;
      if (!desde || !stage) return;
      const z = stage.scaleX();
      const aEscena = (q: Punto) => ({ x: (q.x - stage!.x()) / z, y: (q.y - stage!.y()) / z });
      seleccion.fijar(enteros(elementos(), aEscena(desde), aEscena(puntoDe(m))));
    };
    window.addEventListener("pointermove", mover, true);
    window.addEventListener("pointerup", soltar, true);
  }

  function alElegir(id: string, suma: boolean) {
    if (suma) seleccion.alternar(id);
    else seleccion.fijar([id]);
  }

  function ajustar() {
    if (!stage) return;
    const sigue = encuadrada && mismaVista({ x: stage.x(), y: stage.y(), zoom: stage.scaleX() }, encuadrada);
    stage.width(contenedor.clientWidth || 600);
    stage.height(contenedor.clientHeight || 400);
    if (sigue && contenedor.clientWidth) {
      encuadrar();
      recordar();
    } else recortar();
    stage.batchDraw();
  }

  /** RF-135 y RF-137 · Todo a la vista y centrado. */
  function encuadrar() {
    if (!stage) return;
    const v = vistaAjustada(limitesDe(extension()), { ancho: stage.width(), alto: stage.height() });
    stage.scale({ x: v.zoom, y: v.zoom });
    stage.position({ x: v.x, y: v.y });
    encuadrada = v;
    recortar();
  }

  onMount(() => {
    let vivo = true;
    void import("konva").then((m) => {
      if (!vivo) return;
      K = m.default;
      stage = new K.Stage({ container: contenedor, width: contenedor.clientWidth || 600, height: contenedor.clientHeight || 400, draggable: true });
      capa = new K.Layer();
      stage.add(capa);
      capaDestacado = new K.Layer({ listening: false });
      stage.add(capaDestacado);
      stage.on("mouseover", (ev) => {
        if (ev.evt.buttons === 0) alApuntar(ev.target);
      });
      stage.on("mouseout mousedown", quitarDestacado);
      stage.on("wheel", (ev) => {
        ev.evt.preventDefault();
        if (!stage) return;
        const vieja = stage.scaleX();
        const p = stage.getPointerPosition();
        if (!p) return;
        // Un diagrama encuadrado puede quedar por debajo del mínimo de la rueda.
        const nueva = Math.min(4, Math.max(Math.min(0.05, vieja), ev.evt.deltaY < 0 ? vieja * 1.1 : vieja / 1.1));
        const origen = { x: (p.x - stage.x()) / vieja, y: (p.y - stage.y()) / vieja };
        stage.scale({ x: nueva, y: nueva });
        stage.position({ x: p.x - origen.x * nueva, y: p.y - origen.y * nueva });
        recortar();
        recordar();
      });
      stage.on("dragmove", () => {
        recortar();
        recordar();
      });
      stage.on("click tap", (ev) => {
        if (ev.target === stage && !mano) seleccion.limpiar();
      });
      observador = new ResizeObserver(ajustar);
      observador.observe(contenedor);
      // El cambio de tema altera los atributos de la raíz (como en Panoramica).
      tema = new MutationObserver(() => apariencia++);
      tema.observe(document.documentElement, { attributes: true });
      if (!reponer()) encuadrar();
      listo = true;
    });
    return () => {
      vivo = false;
    };
  });
  onDestroy(() => {
    observador?.disconnect();
    tema?.disconnect();
    stage?.destroy();
  });

  $effect(() => {
    void [escena, cajas, estilos, seleccion.ids, fijados, editable, listo, apariencia];
    if (listo && visto !== escena.documentoId && !untrack(reponer)) untrack(encuadrar);
    if (listo) dibujar();
  });

  // RF-136 · Sin escuchar la capa, el arrastre llega al escenario, que ya se desplaza.
  $effect(() => {
    const m = mano;
    if (listo) capa?.listening(!m);
    untrack(quitarDestacado);
  });

  let ajusteVisto = untrack(() => ajuste);
  $effect(() => {
    if (ajuste === ajusteVisto) return;
    ajusteVisto = ajuste;
    untrack(() => {
      encuadrar();
      recordar();
    });
  });

  // RF-105 · Solo responde a una petición nueva: si dependiera de las cajas,
  // editar el texto volvería a centrar lo último mostrado.
  $effect(() => {
    const r = seleccion.revelar;
    if (!r) return;
    untrack(() => {
      const c = cajas.get(r.id);
      if (!c || !stage) return;
      const z = stage.scaleX();
      stage.position({ x: stage.width() / 2 - (c.x + c.ancho / 2) * z, y: stage.height() / 2 - (c.y + c.alto / 2) * z });
      recortar();
    });
  });
</script>

<div class="secuencias__marco" role="presentation" onpointerdowncapture={empezarRecuadro}>
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
  <div class="secuencias" class:secuencias--mano={modo !== "recuadro"} bind:this={contenedor} role="application" tabindex="0" aria-label={t("lienzo.secuencias")} data-motor="konva" data-listo={listo ? "1" : "0"} onkeydown={alTeclear} onpointerdown={() => contenedor.focus({ preventScroll: true })}></div>
  {#if recuadro}<div class="secuencias__recuadro" data-testid="recuadro" style:left="{recuadro.x}px" style:top="{recuadro.y}px" style:width="{recuadro.ancho}px" style:height="{recuadro.alto}px"></div>{/if}
</div>

<style>
  .secuencias__marco {
    position: relative;
    width: 100%;
    height: 100%;
  }
  .secuencias__recuadro {
    position: absolute;
    border: 1px dashed var(--focus);
    background: color-mix(in srgb, var(--focus) 12%, transparent);
    pointer-events: none;
  }
  .secuencias {
    width: 100%;
    height: 100%;
    background: var(--surface-sunken);
  }
  .secuencias--mano {
    cursor: grab;
  }
  .secuencias--mano:active {
    cursor: grabbing;
  }
  .secuencias:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: calc(-1 * var(--focus-width));
  }
</style>
