// Textos de los diagnósticos de 003 (RF-101, R-006) en las cuatro lenguas.
// El núcleo solo emite código y parámetros; la interfaz compone el texto.
const es = {
  "diag.desconocido": "Diagnóstico {codigo}.",
  "diag.gravedad.error": "Error",
  "diag.gravedad.advertencia": "Advertencia",
  "diag.gravedad.recomendacion": "Recomendación",
  "diag.gravedad.informacion": "Información",
  "diag.REN-REVISION-DESCONOCIDA": "El dibujo corresponde a una versión del texto que ya no existe.",
  "diag.REN-LENGUAJE-NO-ADMITIDO": "No se puede dibujar el lenguaje «{lenguaje}».",
  "diag.REN-OPERACION-DESCONOCIDA": "Ese dibujo ya no está disponible. Se volverá a generar.",
  "diag.REN-MOTOR-FALLO": "No se pudo dibujar el diagrama. Se muestra el último dibujo válido.",
  "diag.REN-TOPE-SUPERADO": "El diagrama es demasiado grande para dibujarlo (máximo {maximo}).",
  "diag.REN-CANCELADA": "Se canceló el dibujo.",
  "diag.REN-SOLICITUD-NO-VALIDA": "Las opciones de dibujo no son válidas ({campo}).",
};

const en: Record<keyof typeof es, string> = {
  "diag.desconocido": "Diagnostic {codigo}.",
  "diag.gravedad.error": "Error",
  "diag.gravedad.advertencia": "Warning",
  "diag.gravedad.recomendacion": "Recommendation",
  "diag.gravedad.informacion": "Information",
  "diag.REN-REVISION-DESCONOCIDA": "The drawing belongs to a version of the text that no longer exists.",
  "diag.REN-LENGUAJE-NO-ADMITIDO": "The language “{lenguaje}” cannot be drawn.",
  "diag.REN-OPERACION-DESCONOCIDA": "That drawing is no longer available. It will be generated again.",
  "diag.REN-MOTOR-FALLO": "The diagram could not be drawn. The last valid drawing is shown.",
  "diag.REN-TOPE-SUPERADO": "The diagram is too large to draw (maximum {maximo}).",
  "diag.REN-CANCELADA": "Drawing was cancelled.",
  "diag.REN-SOLICITUD-NO-VALIDA": "The drawing options are not valid ({campo}).",
};

const pt: Record<keyof typeof es, string> = {
  "diag.desconocido": "Diagnóstico {codigo}.",
  "diag.gravedad.error": "Erro",
  "diag.gravedad.advertencia": "Aviso",
  "diag.gravedad.recomendacion": "Recomendação",
  "diag.gravedad.informacion": "Informação",
  "diag.REN-REVISION-DESCONOCIDA": "O desenho corresponde a uma versão do texto que já não existe.",
  "diag.REN-LENGUAJE-NO-ADMITIDO": "Não é possível desenhar a linguagem «{lenguaje}».",
  "diag.REN-OPERACION-DESCONOCIDA": "Esse desenho já não está disponível. Será gerado novamente.",
  "diag.REN-MOTOR-FALLO": "Não foi possível desenhar o diagrama. Mostra-se o último desenho válido.",
  "diag.REN-TOPE-SUPERADO": "O diagrama é demasiado grande para ser desenhado (máximo {maximo}).",
  "diag.REN-CANCELADA": "O desenho foi cancelado.",
  "diag.REN-SOLICITUD-NO-VALIDA": "As opções de desenho não são válidas ({campo}).",
};

const fr: Record<keyof typeof es, string> = {
  "diag.desconocido": "Diagnostic {codigo}.",
  "diag.gravedad.error": "Erreur",
  "diag.gravedad.advertencia": "Avertissement",
  "diag.gravedad.recomendacion": "Recommandation",
  "diag.gravedad.informacion": "Information",
  "diag.REN-REVISION-DESCONOCIDA": "Le dessin correspond à une version du texte qui n’existe plus.",
  "diag.REN-LENGUAJE-NO-ADMITIDO": "Impossible de dessiner le langage « {lenguaje} ».",
  "diag.REN-OPERACION-DESCONOCIDA": "Ce dessin n’est plus disponible. Il sera généré à nouveau.",
  "diag.REN-MOTOR-FALLO": "Impossible de dessiner le diagramme. Le dernier dessin valide est affiché.",
  "diag.REN-TOPE-SUPERADO": "Le diagramme est trop grand pour être dessiné (maximum {maximo}).",
  "diag.REN-CANCELADA": "Le dessin a été annulé.",
  "diag.REN-SOLICITUD-NO-VALIDA": "Les options de dessin ne sont pas valides ({campo}).",
};

export const diagnosticos = { es, en, pt, fr };
