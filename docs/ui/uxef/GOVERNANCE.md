# Gobernanza y evolución

Repositorio maestro con tags SemVer. PATCH: aclaraciones sin cambiar comportamiento normativo. MINOR: módulos o reglas opcionales compatibles. MAJOR: nuevas obligaciones incompatibles, cambios de significado o migraciones necesarias. Nunca reutilizar identificadores eliminados; marcar deprecados y sucesores. Mantener changelog, fuentes, alcance y fecha de revisión.

Cada proyecto fija versión en `uxef.lock.json`, conserva copia de módulos necesarios y extensiones locales separadas. Registrar ruta base, hash del núcleo si procede, módulos y decisiones. No sobrescribir personalizaciones ni archivos de Spec Kit. Las extensiones no rebajan obligaciones superiores.

Actualización: comparar tags y hashes; identificar cambios locales y colisiones; evaluar reglas nuevas por pantalla; proponer diff y plan; aprobación humana para cambios amplios; migrar en rama, pruebas y rollback mediante Git. Si la fuente maestra no está disponible, marcar versión no verificada. No descargar ni ejecutar código no autorizado.

Propuestas de agentes: documentar problema, alternativa, evidencia, alcance, riesgos y regla candidata. Revisar por responsable; asignar ID permanente y versión solo tras aprobación. No auto-publicar ni imponer una propuesta a otros proyectos.
