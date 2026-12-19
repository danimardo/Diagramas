# Evidencias y referencias

Consulta: 13-12-2026. Síntesis propia, no reproducción de estándares. S08 es estándar normativo; S10 guía de implementación; S01–S07/S09/S11 recomendaciones y estudios con alcance concreto; S12–S14 documentación de herramientas. P = decisiones UXEF propias. No se atribuyen a fuentes los umbrales de complejidad, pesos de auditoría ni políticas de agentes.

| ID | Fuente y enlace | Uso y alcance |
|---|---|---|
| S01 | [NN/g — Website Forms Usability](https://www.nngroup.com/articles/web-form-design/) | Recorrido, agrupación, contexto y teclado. |
| S02 | Baymard — [multicolumn forms](https://baymard.com/research-articles/avoid-multi-column-forms), [field width](https://baymard.com/research-articles/form-field-usability-matching-user-expectations) | Investigación principalmente de comercio electrónico; no extrapolar sin validación a administración profesional. |
| S03 | [GOV.UK — Text input](https://design-system.service.gov.uk/components/text-input/) | Etiquetas y controles de ancho ajustado. |
| S04 | [IBM Carbon — Forms](https://www.carbondesignsystem.com/building-blocks/core/patterns/forms) y [component guidance](https://www.carbondesignsystem.com/building-blocks/core/components/form/guidelines) | Formularios de producto, alineación y layout. |
| S05 | [Microsoft Fluent 2 — Layout](https://fluent2.microsoft.design/layout) | Espaciado, cuadrícula y adaptación. |
| S06 | [Android / Material — Adaptive layouts](https://developer.android.com/codelabs/adaptive-material-guidance) | Patrones lista-detalle, panel de apoyo y feed; generalización propia a web/escritorio. |
| S07 | [SAP — Form and Object Page](https://help.sap.com/docs/app-development/developing-business-applications-using-productivity-tools/form-and-object-page) | Organización de objetos empresariales complejos. |
| S08 | [W3C — WCAG 2.2](https://www.w3.org/TR/WCAG22/), [reflow](https://www.w3.org/WAI/WCAG22/Understanding/reflow) | Criterios A/AA aplicables a web, excepciones y alcance normativo. |
| S09 | [W3C Design System — Forms](https://design-system.w3.org/styles/forms.html) | Nombres, anchuras y acciones. |
| S10 | [WAI-ARIA APG — Patterns](https://www.w3.org/WAI/ARIA/apg/patterns/) | Semántica y teclado para patrones interactivos. |
| S11 | [NN/g — Progressive Disclosure](https://www.nngroup.com/articles/progressive-disclosure/) | Mostrar lo necesario y diferir complejidad. |
| S12 | [Playwright — Accessibility testing](https://playwright.dev/docs/accessibility-testing) | Automatización axe; cobertura parcial. |
| S13 | [Playwright — Visual comparisons](https://playwright.dev/docs/test-snapshots) | Regresión visual con referencias controladas. |
| S14 | [Spec Kit quickstart](https://github.github.com/spec-kit/quickstart), [guía de flujo](https://github.com/github/spec-kit/blob/main/docs/reference/agentic-sdd.md), [upgrade](https://github.github.com/spec-kit/upgrade.html) | Flujo y artefactos; verificar la versión instalada y modo de invocación. |

## Resolución de aparentes contradicciones
La evidencia de formularios secuenciales favorece un eje de lectura único; los patrones de objetos empresariales y diseños adaptativos permiten grupos y paneles cuando aportan valor. No son reglas incompatibles si se distingue la tarea. No adoptar un ancho de campo exacto por estética: los controles deben admitir edición, zoom y localización. WCAG no obliga a rellenar una pantalla panorámica. Automatización de accesibilidad y capturas no certifican conformidad ni sustituyen pruebas con usuarios.

## Investigación pendiente
Esta versión no es una revisión sistemática de literatura ni un estudio de usuarios. Apple HIG, Ant Design, Atlassian e ISO 9241 pueden ampliarse en futuras versiones; no se declaran como fuentes comprobadas de esta entrega. Las decisiones específicas de tu aplicación requieren inspección del repositorio y tareas de usuario.
