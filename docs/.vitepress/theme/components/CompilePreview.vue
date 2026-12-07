<script setup lang="ts">
import { ref } from 'vue'

// Each example is real compiler output, without the comments the compiler
// adds to keep line numbers.
const examples = [
  {
    name: 'Loops',
    blade: `<ul>
@for (_, order := range Orders)
    <li @class(M{"paid": order.Paid()})>
        {{ order.Customer }} · {{ printf("$%.2f", order.Total / 100.0) }}
    </li>
@empty
    <li>No orders yet</li>
@endfor
</ul>`,
    compiled: `<ul>
{{range $loop := bladeLoop $.Orders nil}}{{$order := $loop.Value}}
    <li {{bladeClass (bladeArray "paid" (bladeCall $order "Paid"))}}>
        {{bladeEcho $order.Customer}} · {{bladeEcho (printf "$%.2f" (bladeDiv $order.Total 100.0))}}
    </li>
{{else}}
    <li>No orders yet</li>
{{end}}
</ul>`,
  },
  {
    name: 'Conditions',
    blade: `@if (User != nil && User.IsAdmin())
    <a href="{{ route("admin") }}">Admin</a>
@elseif (User != nil)
    Hello, {{ User.Name }}
@else
    <a href="/login">Log in</a>
@endif`,
    compiled: `{{if (and (not (bladeEq $.User nil)) (bladeTruthy (bladeCall $.User "IsAdmin")))}}
    <a href="{{bladeEcho (route "admin")}}">Admin</a>
{{else if (not (bladeEq $.User nil))}}
    Hello, {{bladeEcho $.User.Name}}
{{else}}
    <a href="/login">Log in</a>
{{end}}`,
  },
]

const active = ref(0)
</script>

<template>
  <section class="compile-preview" aria-label="A Blade view and the html/template it compiles to">
    <div class="compile-preview__tabs" role="tablist">
      <button
        v-for="(example, i) in examples"
        :key="example.name"
        role="tab"
        :aria-selected="active === i"
        :class="{ active: active === i }"
        @click="active = i"
      >
        {{ example.name }}
      </button>
    </div>
    <div class="compile-preview__panes">
      <figure>
        <figcaption><span class="dot dot--blade"></span>resources/views/orders.blade</figcaption>
        <pre><code>{{ examples[active].blade }}</code></pre>
      </figure>
      <div class="compile-preview__arrow" aria-hidden="true">
        <span>compiles at boot</span>
      </div>
      <figure>
        <figcaption><span class="dot dot--go"></span>html/template</figcaption>
        <pre><code>{{ examples[active].compiled }}</code></pre>
      </figure>
    </div>
  </section>
</template>
