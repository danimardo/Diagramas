// 004 T019 (R1-03) · Cola por documento con una sola petición AplicarCambios
// en vuelo; ante DOC-REVISION-OBSOLETA se rebasan los cambios pendientes con
// ChangeSet.map sobre los recibidos y se reintenta, sin perder pulsaciones.
import { ChangeSet, Text } from "@codemirror/state";
import { describe, expect, it } from "vitest";
import { FalloDominio } from "../../shared/puertos";
import type { Cambio } from "../../shared/contratos-espacio";
import { Sincronizador, type PuertoSincronizacion } from "./sincronizacion";

/** Servidor de pruebas que se comporta como el documento de Go: revisión base exacta o DOC-REVISION-OBSOLETA. */
class Servidor {
  texto: string;
  revision = 0;
  peticiones: { revisionBase: number; cambios: Cambio[]; grupo: string }[] = [];
  enVuelo = 0;
  maxEnVuelo = 0;
  fallo: string | null = null;
  constructor(texto: string) {
    this.texto = texto;
  }
  puerto(): PuertoSincronizacion {
    return {
      aplicar: async (s) => {
        this.peticiones.push(s);
        this.enVuelo++;
        this.maxEnVuelo = Math.max(this.maxEnVuelo, this.enVuelo);
        try {
          await Promise.resolve();
          if (this.fallo) throw new FalloDominio({ codigo: this.fallo });
          if (s.revisionBase !== this.revision) throw new FalloDominio({ codigo: "DOC-REVISION-OBSOLETA" });
          let t = this.texto;
          for (const c of s.cambios) t = t.slice(0, c.desde) + c.texto + t.slice(c.hasta);
          this.texto = t;
          return { revision: ++this.revision };
        } finally {
          this.enVuelo--;
        }
      },
      leer: async () => ({ texto: this.texto, revision: this.revision }),
    };
  }
  /** Otra vista edita el documento. */
  externo(desde: number, hasta: number, texto: string) {
    this.texto = this.texto.slice(0, desde) + texto + this.texto.slice(hasta);
    this.revision++;
  }
}

/** Vista simulada: el texto que ve la persona y los cambios que le llegan de fuera. */
class Vista {
  doc: Text;
  sync: Sincronizador;
  confirmados: { texto: string; revision: number }[] = [];
  constructor(servidor: Servidor) {
    this.doc = Text.of(servidor.texto.split("\n"));
    this.sync = new Sincronizador({
      texto: servidor.texto,
      revision: servidor.revision,
      puerto: servidor.puerto(),
      alRemoto: (c) => {
        this.doc = c.apply(this.doc);
      },
      alConfirmar: (texto, revision) => this.confirmados.push({ texto, revision }),
      ahora: () => 0,
    });
  }
  escribir(desde: number, hasta: number, insert: string) {
    const c = ChangeSet.of({ from: desde, to: hasta, insert }, this.doc.length);
    this.doc = c.apply(this.doc);
    this.sync.local(c);
  }
  get texto() {
    return this.doc.toString();
  }
}

describe("una sola petición en vuelo", () => {
  it("compone las pulsaciones mientras la primera está en vuelo y las envía juntas con la revisión nueva", async () => {
    const s = new Servidor("");
    const v = new Vista(s);
    v.escribir(0, 0, "h");
    v.escribir(1, 1, "o");
    v.escribir(2, 2, "l");
    v.escribir(3, 3, "a");
    await v.sync.vaciar();
    expect(s.maxEnVuelo).toBe(1);
    expect(s.peticiones.map((p) => p.revisionBase)).toEqual([0, 1]);
    expect(s.peticiones[0]!.cambios).toEqual([{ desde: 0, hasta: 0, texto: "h" }]);
    expect(s.peticiones[1]!.cambios).toEqual([{ desde: 1, hasta: 1, texto: "ola" }]);
    expect(s.texto).toBe("hola");
    expect(v.sync.revision).toBe(2);
    expect(v.confirmados.at(-1)).toEqual({ texto: "hola", revision: 2 });
  });

  it("envía los cambios de atrás hacia delante para que Go los aplique en orden sin recalcular posiciones", async () => {
    const s = new Servidor("abcdef");
    const v = new Vista(s);
    v.escribir(0, 1, "X"); // sale solo
    v.escribir(2, 3, "Y");
    v.escribir(4, 5, "Z");
    await v.sync.vaciar();
    expect(s.texto).toBe("XbYdZf");
    const [, segunda] = s.peticiones;
    expect(segunda!.cambios.map((c) => c.desde)).toEqual([4, 2]);
  });

  it("no envía nada si las pulsaciones se compensan", async () => {
    const s = new Servidor("ab");
    const v = new Vista(s);
    v.escribir(0, 0, "x"); // en vuelo
    v.escribir(1, 1, "y");
    v.escribir(1, 2, ""); // borra la «y»: neto, nada
    await v.sync.vaciar();
    expect(s.peticiones).toHaveLength(1);
    expect(s.texto).toBe("xab");
  });

  it("agrupa el deshacer por pausa, espacio o borrado", async () => {
    let t = 0;
    const s = new Servidor("");
    const sync = new Sincronizador({ texto: "", revision: 0, puerto: s.puerto(), alRemoto: () => {}, ahora: () => t });
    let doc = Text.of([""]);
    const teclear = async (pos: number, texto: string, ms: number) => {
      t += ms;
      const c = ChangeSet.of({ from: pos, insert: texto }, doc.length);
      doc = c.apply(doc);
      sync.local(c);
      await sync.vaciar();
    };
    await teclear(0, "a", 10);
    await teclear(1, "b", 100);
    await teclear(2, " ", 100);
    await teclear(3, "c", 100);
    await teclear(4, "d", 1500);
    const grupos = s.peticiones.map((p) => p.grupo);
    expect(grupos[0]).toBe(grupos[1]);
    expect(grupos[2]).not.toBe(grupos[1]); // el espacio abre un paso
    expect(grupos[4]).not.toBe(grupos[3]); // la pausa de más de 1 s también
  });
});

describe("DOC-REVISION-OBSOLETA", () => {
  it("rebasa los cambios pendientes sobre los recibidos y los reintenta", async () => {
    const s = new Servidor("Table a {}\nTable b {}");
    const v = new Vista(s);
    s.externo(0, 0, "// otra vista\n"); // revisión 1 que esta vista aún no conoce
    v.escribir(6, 7, "A"); // «a» → «A», sobre la revisión 0
    await v.sync.vaciar();
    expect(s.texto).toBe("// otra vista\nTable A {}\nTable b {}");
    expect(v.texto).toBe(s.texto);
    expect(s.peticiones.map((p) => p.revisionBase)).toEqual([0, 1]);
    expect(v.sync.revision).toBe(2);
  });

  it("lo tecleado mientras se lee el texto vigente no se pierde", async () => {
    const s = new Servidor("Table a {}");
    const v = new Vista(s);
    const puerto = s.puerto();
    let leida!: () => void;
    const lectura = new Promise<void>((r) => (leida = r));
    let pedida!: () => void;
    const enLectura = new Promise<void>((r) => (pedida = r));
    v.sync = new Sincronizador({
      texto: s.texto,
      revision: 0,
      puerto: { aplicar: puerto.aplicar, leer: async () => (pedida(), await lectura, puerto.leer()) },
      alRemoto: (c) => {
        v.doc = c.apply(v.doc);
      },
      ahora: () => 0,
    });
    s.externo(0, 0, "// otra vista\n");
    v.escribir(10, 10, "/");
    await enLectura;
    v.escribir(11, 11, "/ B");
    leida();
    await v.sync.vaciar();
    expect(v.sync.error).toBeNull();
    expect(s.texto).toBe("// otra vista\nTable a {}// B");
    expect(v.texto).toBe(s.texto);
  });

  it("dos vistas que editan a la vez convergen y no pierden pulsaciones (aleatorio con semilla)", async () => {
    for (let semilla = 1; semilla <= 40; semilla++) {
      let x = semilla * 2654435761;
      const azar = (n: number) => {
        x = (x * 1103515245 + 12345) % 2147483648;
        return x % n;
      };
      const s = new Servidor("0123456789");
      const a = new Vista(s);
      const b = new Vista(s);
      const escritas: string[] = [];
      for (let i = 0; i < 12; i++) {
        const v = azar(2) ? a : b;
        const pos = azar(v.doc.length + 1);
        const marca = String.fromCharCode(65 + (i % 26)) + i;
        escritas.push(marca);
        v.escribir(pos, pos, marca);
        if (azar(3) === 0) await Promise.resolve();
      }
      await Promise.all([a.sync.vaciar(), b.sync.vaciar()]);
      // El evento de revisión de Go llega a las dos vistas.
      await Promise.all([a, b].map((v) => v.sync.externo({ texto: s.texto, revision: s.revision })));
      await Promise.all([a.sync.vaciar(), b.sync.vaciar()]);
      expect(a.texto, `semilla ${semilla}`).toBe(s.texto);
      expect(b.texto, `semilla ${semilla}`).toBe(s.texto);
      // Una inserción puede partir a otra, pero ningún carácter se pierde.
      const orden = (t: string) => [...t].sort().join("");
      expect(orden(s.texto), `semilla ${semilla}`).toBe(orden("0123456789" + escritas.join("")));
    }
  });

  it("recibe un cambio externo sin edición local y lo aplica a la vista", async () => {
    const s = new Servidor("hola");
    const v = new Vista(s);
    s.externo(4, 4, " mundo");
    await v.sync.externo({ texto: s.texto, revision: s.revision });
    expect(v.texto).toBe("hola mundo");
    expect(v.sync.revision).toBe(1);
  });

  it("ignora un texto que no es más nuevo", async () => {
    const s = new Servidor("hola");
    const v = new Vista(s);
    await v.sync.externo({ texto: "otra cosa", revision: 0 });
    expect(v.texto).toBe("hola");
  });
});

describe("fallos que no son de revisión", () => {
  it("conserva el texto local, informa el código y se recupera con la siguiente edición", async () => {
    const s = new Servidor("ab");
    const errores: (string | null)[] = [];
    const v = new Vista(s);
    v.sync = new Sincronizador({
      texto: "ab", revision: 0, puerto: s.puerto(), alRemoto: () => {}, alError: (c) => errores.push(c), ahora: () => 0,
    });
    s.fallo = "VAL-TOPE-SUPERADO";
    v.escribir(2, 2, "c");
    await v.sync.vaciar();
    expect(v.texto).toBe("abc"); // nada se pierde
    expect(s.texto).toBe("ab");
    expect(errores).toEqual(["VAL-TOPE-SUPERADO"]);
    expect(s.peticiones).toHaveLength(1); // no reintenta en bucle
    s.fallo = null;
    v.escribir(3, 3, "d");
    await v.sync.vaciar();
    expect(s.texto).toBe("abcd");
    expect(errores.at(-1)).toBeNull();
  });
});

describe("cambiosDesde", () => {
  it("traslada una posición de una revisión anterior a través de lo confirmado y lo pendiente", async () => {
    const s = new Servidor("Table a {}");
    const v = new Vista(s);
    v.escribir(0, 0, "// c\n"); // 5 caracteres delante
    await v.sync.vaciar();
    v.escribir(0, 0, "!"); // pendiente (revisión 1 + 1 carácter)
    const c0 = v.sync.cambiosDesde(0);
    expect(c0).not.toBeNull();
    expect(c0!.mapPos(6)).toBe(6 + 5 + 1);
    expect(v.sync.cambiosDesde(1)!.mapPos(6)).toBe(7);
    expect(v.sync.cambiosDesde(99)).toBeNull();
    await v.sync.vaciar();
  });

  it("devuelve null para una revisión que el registro ya no conserva", async () => {
    const s = new Servidor("");
    const v = new Vista(s);
    for (let i = 0; i < 300; i++) {
      v.escribir(v.doc.length, v.doc.length, "x");
      await v.sync.vaciar();
    }
    expect(v.sync.cambiosDesde(0)).toBeNull();
    expect(v.sync.cambiosDesde(299)).not.toBeNull();
  });
});
