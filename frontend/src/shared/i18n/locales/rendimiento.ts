// Textos de 017: modo de rendimiento y carga progresiva del lienzo (RNF-072).
// Mismas claves y marcas en las cuatro lenguas.
const es = {
  "rendimiento.titulo": "Modo de rendimiento",
  "rendimiento.motivo.tamaño": "El diagrama supera el tamaño de referencia.",
  "rendimiento.motivo.fluidez": "La navegación del lienzo iba poco fluida.",
  "rendimiento.explicacion": "Para que el lienzo responda mejor, se reduce lo siguiente:",
  "rendimiento.reduce.efectos": "Los paneles pasan de translúcidos a opacos.",
  "rendimiento.reduce.zonas": "Solo se dibujan los elementos visibles y, en los diagramas grandes, se cargan por zonas.",
  "rendimiento.reduce.detalle": "Al alejar, las tablas muestran menos detalle.",
  "rendimiento.conserva": "La búsqueda sigue completa y el archivo no cambia.",
  "rendimiento.carga": "Cargando el lienzo: {n} de {total}",
  "rendimiento.cargaDetenida": "Carga detenida: {n} de {total}",
  "rendimiento.detener": "Detener la carga",
  "rendimiento.continuar": "Continuar la carga",
  "rendimiento.zona": "Zona sin cargar",
};

const en: typeof es = {
  "rendimiento.titulo": "Performance mode",
  "rendimiento.motivo.tamaño": "The diagram exceeds the reference size.",
  "rendimiento.motivo.fluidez": "Canvas navigation was not smooth enough.",
  "rendimiento.explicacion": "To keep the canvas responsive, the following is reduced:",
  "rendimiento.reduce.efectos": "Panels change from translucent to opaque.",
  "rendimiento.reduce.zonas": "Only visible elements are drawn, and large diagrams load by area.",
  "rendimiento.reduce.detalle": "When you zoom out, tables show less detail.",
  "rendimiento.conserva": "Search remains complete and the file does not change.",
  "rendimiento.carga": "Loading the canvas: {n} of {total}",
  "rendimiento.cargaDetenida": "Loading stopped: {n} of {total}",
  "rendimiento.detener": "Stop loading",
  "rendimiento.continuar": "Continue loading",
  "rendimiento.zona": "Area not loaded",
};

const pt: typeof es = {
  "rendimiento.titulo": "Modo de desempenho",
  "rendimiento.motivo.tamaño": "O diagrama excede o tamanho de referência.",
  "rendimiento.motivo.fluidez": "A navegação na tela estava pouco fluida.",
  "rendimiento.explicacion": "Para que a tela responda melhor, reduz-se o seguinte:",
  "rendimiento.reduce.efectos": "Os painéis passam de translúcidos a opacos.",
  "rendimiento.reduce.zonas": "Só são desenhados os elementos visíveis e os diagramas grandes são carregados por zonas.",
  "rendimiento.reduce.detalle": "Ao afastar, as tabelas mostram menos detalhe.",
  "rendimiento.conserva": "A pesquisa continua completa e o arquivo não muda.",
  "rendimiento.carga": "Carregando a tela: {n} de {total}",
  "rendimiento.cargaDetenida": "Carregamento interrompido: {n} de {total}",
  "rendimiento.detener": "Interromper o carregamento",
  "rendimiento.continuar": "Continuar o carregamento",
  "rendimiento.zona": "Zona não carregada",
};

const fr: typeof es = {
  "rendimiento.titulo": "Mode performance",
  "rendimiento.motivo.tamaño": "Le diagramme dépasse la taille de référence.",
  "rendimiento.motivo.fluidez": "La navigation dans le canevas n'était pas assez fluide.",
  "rendimiento.explicacion": "Pour que le canevas réponde mieux, les éléments suivants sont réduits :",
  "rendimiento.reduce.efectos": "Les panneaux translucides deviennent opaques.",
  "rendimiento.reduce.zonas": "Seuls les éléments visibles sont dessinés et les grands diagrammes sont chargés par zones.",
  "rendimiento.reduce.detalle": "En dézoomant, les tables affichent moins de détails.",
  "rendimiento.conserva": "La recherche reste complète et le fichier ne change pas.",
  "rendimiento.carga": "Chargement du canevas : {n} sur {total}",
  "rendimiento.cargaDetenida": "Chargement arrêté : {n} sur {total}",
  "rendimiento.detener": "Arrêter le chargement",
  "rendimiento.continuar": "Continuer le chargement",
  "rendimiento.zona": "Zone non chargée",
};

export const rendimiento = { es, en, pt, fr };
