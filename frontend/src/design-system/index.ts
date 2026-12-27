// @diagramas/design-system 0.1.0 (D-001-3). Origen y licencias: ./INVENTARIO.md.
export const NOMBRE = "@diagramas/design-system";
export const VERSION = "0.1.0";

export { Button, IconButton } from "./buttons/index.js";
export { default as Checkbox } from "./forms/Checkbox.svelte";
export { default as Radio } from "./forms/Radio.svelte";
export { default as Select } from "./forms/Select.svelte";
export { default as Input } from "./forms/Input.svelte";
export { default as Switch } from "./forms/Switch.svelte";
export { default as FormField } from "./forms/FormField.svelte";
export { default as Tabs } from "./navigation/Tabs.svelte";
export { default as TabPanel } from "./navigation/TabPanel.svelte";
export { default as SegmentedControl } from "./navigation/SegmentedControl.svelte";
export { default as Alert } from "./feedback/Alert.svelte";
export { default as Dialog } from "./feedback/Dialog.svelte";
export { default as EmptyState } from "./feedback/EmptyState.svelte";
export { colocar, flotar } from "./feedback/flotante.js";
export { default as GlassPanel } from "./glass/GlassPanel.svelte";
export { default as GlassSurface } from "./glass/GlassSurface.svelte";
export { default as Surface } from "./primitives/Surface.svelte";
export { default as Stack } from "./primitives/Stack.svelte";
export { default as HStack } from "./primitives/HStack.svelte";
export { default as Heading } from "./typography/Heading.svelte";
export { default as Text } from "./typography/Text.svelte";
export { Icon, ICONOS } from "./icons/index.js";
export type { NombreIcono } from "./icons/index.js";
export { trapFocus } from "./core/focusTrap.js";
