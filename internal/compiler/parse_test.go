package compiler

import (
	"testing"
	"text/template/parse"
)

// runtimeFuncs are the names compiled views call, which the runtime defines.
var runtimeFuncs = []string{
	"render", "bladeOuter", "bladeFinish", "bladeAdd", "bladeArray", "bladeAware", "bladeCall", "bladeClass", "bladeComponentEnd",
	"bladeComponentReady", "bladeComponentStart", "bladeComponentView", "bladeConcat", "bladeCond",
	"bladeConvert", "bladeCtx", "bladeDiv", "bladeEcho", "bladeEnv", "bladeEq", "bladeErrors", "bladeFor",
	"bladeGe", "bladeGt", "bladeIf", "bladeIndex", "bladeInject", "bladeJS", "bladeLe", "bladeLen",
	"bladeList", "bladeLiteral", "bladeLoop", "bladeLt", "bladeMod", "bladeMul", "bladeNeg", "bladeOnce",
	"bladeOr", "bladePrepend", "bladeProps", "bladePush", "bladeRaw", "bladeScope", "bladeSlot",
	"bladeSpread", "bladeStack", "bladeStatic", "bladeStaticCall", "bladeStyle", "bladeSub", "bladeTruthy",
	"bladeView", "bladeViewExists", "bladeWith", "can", "cannot", "auth", "guest", "error", "errors",
	"session", "user", "csrfField", "methodField", "vite", "viteReactRefresh", "dump",
}

func TestCompiledViewsParseAsTemplates(t *testing.T) {
	src := `@extends("layouts.app")
@section("title", "Orders")
@section("content")
    @push("scripts")<script src="/a.js"></script>@endpush
    @once <style></style> @endonce
    @if (len(Orders) > 0)
        @for (_, order := range Orders)
            <x-card :title="order.Name" class="mt-2">
                <x-slot:footer>{{ loop.Iteration }}</x-slot>
                {{ order.Total * 2 }} @class(M{"paid": order.Paid})
            </x-card>
        @empty
            <p>None</p>
        @endfor
    @elseif (Search != "")
        @switch (Status)
            @case ("a", "b") A @break
            @default Other
        @endswitch
    @else
        @include("partials.empty", M{"compact": true})
    @endif
    @go(total := 0)
    @for (i := 0; i < 3; i++) @go(total += i) @endfor
    <x-dynamic-component :component="Kind" />
    @auth {{ user().Name }} @endauth
    @error("title") {{ message }} @enderror
    @hasSection("title") yes @endif
    @fragment("rows") <tr></tr> @endfragment
@endsection
`
	result, err := compileTest(t, src)
	if err != nil {
		t.Fatal(err)
	}
	funcs := map[string]any{}
	for _, name := range runtimeFuncs {
		funcs[name] = true
	}
	builtins := map[string]any{"and": true, "or": true, "not": true, "index": true, "slice": true, "len": true, "print": true, "printf": true}
	if _, err := parse.Parse("page", result.Main+result.Defines, "", "", funcs, builtins); err != nil {
		t.Fatalf("the compiled view doesn't parse: %v\n%s%s", err, result.Main, result.Defines)
	}
}
