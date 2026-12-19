// elkjs busca el objeto global en window, global o self; ni vm ni QuickJS los
// definen. Se importa antes que elkjs (los import se evalúan en orden).
globalThis.self ??= globalThis;
