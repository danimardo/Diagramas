// 007 RF-112a · Konva dibuja trazados, no SVG: convierte las figuras de un icono
// del catálogo (cuadro de 24 × 24) en datos de trazado.

const num = (e: Element, a: string) => Number(e.getAttribute(a) ?? 0);

const elipse = (cx: number, cy: number, rx: number, ry: number) => `M${cx - rx},${cy}a${rx},${ry} 0 1,0 ${2 * rx},0a${rx},${ry} 0 1,0 ${-2 * rx},0Z`;

export function trazosDeIcono(dentro: string): string[] {
  const doc = new DOMParser().parseFromString(`<svg xmlns="http://www.w3.org/2000/svg">${dentro}</svg>`, "image/svg+xml");
  return [...doc.documentElement.children].flatMap((e) => {
    switch (e.localName) {
      case "path":
        return [e.getAttribute("d") ?? ""];
      case "circle":
        return [elipse(num(e, "cx"), num(e, "cy"), num(e, "r"), num(e, "r"))];
      case "ellipse":
        return [elipse(num(e, "cx"), num(e, "cy"), num(e, "rx"), num(e, "ry"))];
      case "line":
        return [`M${num(e, "x1")},${num(e, "y1")}L${num(e, "x2")},${num(e, "y2")}`];
      case "rect": {
        const [x, y, w, h] = [num(e, "x"), num(e, "y"), num(e, "width"), num(e, "height")];
        return [`M${x},${y}h${w}v${h}h${-w}Z`];
      }
      case "polyline":
      case "polygon":
        return [`M${(e.getAttribute("points") ?? "").trim()}${e.localName === "polygon" ? "Z" : ""}`];
      default:
        return [];
    }
  });
}
