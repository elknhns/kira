//go:build js && wasm

// Command wasm mengekspor engine ke JavaScript sebagai globalThis.kiraEngine:
//
//	kiraEngine.project(input: object) → { ok: true, result: string } | { ok: false, error: string }
//	kiraEngine.monteCarlo({ input, paths, seed, volatility }) → sama
//
// Input dibaca langsung dari objek JS dan hasil ditulis dengan Result.AppendJSON, supaya
// encoding/json tidak ikut masuk ke file WASM. Hasilnya byte-identik dengan Go native.
package main

import (
	"syscall/js"

	"kira/packages/engine"
)

func main() {
	api := js.Global().Get("Object").New()
	api.Set("project", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeObject {
			return fail("project(input) butuh satu objek")
		}
		in, err := decodeInput(args[0])
		if err != nil {
			return fail(err.Error())
		}
		res, err := engine.Project(in)
		if err != nil {
			return fail(err.Error())
		}
		return map[string]any{"ok": true, "result": string(res.AppendJSON(nil))}
	}))
	api.Set("monteCarlo", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeObject {
			return fail("monteCarlo(options) butuh satu objek")
		}
		in, err := decodeInput(args[0].Get("input"))
		if err != nil {
			return fail(err.Error())
		}
		mc := engine.MCInput{Input: in, Paths: integer(args[0], "paths"), Seed: uint64(num(args[0], "seed")), Volatility: num(args[0], "volatility")}
		res, err := engine.MonteCarlo(mc)
		if err != nil {
			return fail(err.Error())
		}
		return map[string]any{"ok": true, "result": string(res.AppendJSON(nil))}
	}))
	js.Global().Set("kiraEngine", api)
	if ready := js.Global().Get("onKiraEngineReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {} // runtime Go harus tetap hidup supaya fungsi di atas bisa dipanggil
}

func fail(msg string) map[string]any { return map[string]any{"ok": false, "error": msg} }
