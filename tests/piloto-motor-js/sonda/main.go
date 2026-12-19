// Sonda del piloto: construcciones de JS sueltas en QuickJS (qjs v0.0.6),
// cada una en un runtime nuevo, para localizar qué rompe la ejecución.
package main

import (
	"fmt"
	"os"

	"github.com/fastschema/qjs"
)

func probar(nombre, codigo string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-28s PÁNICO %.80v\n", nombre, r)
		}
	}()
	rt, err := qjs.New(qjs.Option{CWD: os.TempDir()})
	if err != nil {
		fmt.Println(nombre, err)
		return
	}
	defer rt.Close()
	v, err := rt.Context().Eval("sonda.js", qjs.Code(codigo))
	if err != nil {
		fmt.Printf("%-28s error %.80v\n", nombre, err)
		return
	}
	fmt.Printf("%-28s ok %.60s\n", nombre, v.String())
	v.Free()
}

func main() {
	if d := os.Getenv("PILOTO_PAQUETES"); d != "" {
		probarPaquetes(d)
		return
	}
	casos := [][2]string{
		{"propiedad unicode", `/\p{L}+/u.test("ñandú")`},
		{"propiedad ID_Start", `/\p{ID_Start}/u.test("a")`},
		{"flag v", `new RegExp("[\\p{L}--[a-z]]", "v").test("Ñ")`},
		{"grupos con nombre", `/(?<a>x)/.exec("x").groups.a`},
		{"lookbehind", `/(?<=a)b/.test("ab")`},
		{"Intl", `typeof Intl`},
		{"Intl.Segmenter", `typeof Intl !== "undefined" && typeof Intl.Segmenter`},
		{"structuredClone", `typeof structuredClone`},
		{"WeakRef", `typeof WeakRef`},
		{"TextEncoder", `typeof TextEncoder`},
		{"toSorted", `[3,1,2].toSorted().join()`},
		{"String.raw grande", `String.raw` + "`" + `\u0041` + "`"},
		{"BigInt", `(2n**64n).toString()`},
		{"Proxy", `new Proxy({}, {get:()=>1}).x`},
		{"regex grande", `new RegExp("(" + Array.from({length:3000},(_, i)=>"a"+i).join("|") + ")").test("a2999")`},
		{"cadena 1 MB", `"x".repeat(1<<20).length`},
		{"normalize", `"é".normalize("NFD").length`},
		{"localeCompare", `"a".localeCompare("b")`},
		{"toLocaleString", `(1234.5).toLocaleString("es")`},
		{"Date toLocale", `new Date(0).toLocaleDateString("es")`},
		{"Atomics", `typeof Atomics`},
		{"queueMicrotask", `typeof queueMicrotask`},
		{"setTimeout", `typeof setTimeout`},
		{"campo privado", "class A{#x=1;get(){return this.#x}} new A().get()"},
		{"método privado", "class A{#m(){return 2} g(){return this.#m()}} new A().g()"},
		{"#x in", "class A{#x; static es(o){return #x in o}} A.es(new A())"},
		{"bloque estático", "class A{static v; static {A.v=3}} A.v"},
		{"campo estático flecha", "class A{static f=()=>4} A.f()"},
		{"accesor privado estático", "class A{static #p=5; static get p(){return A.#p}} A.p"},
		{"??= y ||=", "let o={}; o.a??=1; o.b||=2; o.a+o.b"},
		{"super en objeto", "const p={h(){return 6}}; const o={__proto__:p,h(){return super.h()}}; o.h()"},
		{"async generador", "(async function*(){yield 1})().next().then(x=>x.value)"},
		{"for await", "(async()=>{let n=0; for await (const x of [1,2]) n+=x; return n})()"},
		{"clase en expresión computada", "const k=\"z\"; class A{[k](){return 7}} new A().z()"},
		{"herencia de Array", "class L extends Array{} new L(3).length"},
		{"herencia de Error", "class E extends Error{constructor(){super(\"x\");this.name=\"E\"}} new E().name"},
		{"herencia de Map", "class M extends Map{} new M([[1,2]]).get(1)"},
		{"getter en clase con super", "class A{get v(){return 8}} class B extends A{get v(){return super.v+1}} new B().v"},
		{"Symbol.iterator", "[...{*[Symbol.iterator](){yield 9}}][0]"},
		{"etiqueta de plantilla", "((s,...v)=>s.raw[0])`a\\\\n`"},
		{"Reflect.construct", "Reflect.construct(Date,[0]).getTime()"},
		{"Object.groupBy", "typeof Object.groupBy"},
		{"Array.fromAsync", "typeof Array.fromAsync"},
		{"Promise.withResolvers", "typeof Promise.withResolvers"},
		{"Set métodos", "typeof new Set().union"},
		{"memoria 64 MB", `let a=[]; for(let i=0;i<64;i++) a.push(new Uint8Array(1<<20)); a.length`},
		{"memoria 512 MB", `let a=[]; for(let i=0;i<512;i++) a.push(new Uint8Array(1<<20)); a.length`},
		{"objetos 5e6", `let a=[]; for(let i=0;i<5e6;i++) a.push({i}); a.length`},
		{"funciones 2e5", `let s=""; for(let i=0;i<2e5;i++) s+="function f"+i+"(){return "+i+"}\\n"; (0,eval)(s); typeof f199999`},
	}
	for _, c := range casos {
		probar(c[0], c[1])
	}
}
