<script setup lang="ts">
import { computed, ref } from 'vue'

interface File {
  name: string
  source: string
}

interface Example {
  name: string
  files: File[]
}

const examples: Example[] = [
  {
    name: 'Layouts',
    files: [
      {
        name: 'layouts/app.blade',
        source: `<html>
<head>
    <title>@yield("title", "Home") · {{ config().App.Name }}</title>
    @stack("styles")
</head>
<body>
    @hasSection("header")
        <header>@yield("header")</header>
    @endif

    <main>@yield("content")</main>
</body>
</html>`,
      },
      {
        name: 'orders/index.blade',
        source: `@extends("layouts.app")

@section("title", "Orders")

@section("header")
    <h1>Orders</h1>
@endsection

@section("content")
    @include("orders._table", M{"compact": true})
@endsection`,
      },
    ],
  },
  {
    name: 'Components',
    files: [
      {
        name: 'components/alert.blade',
        source: `@props(M{"type": "info"})

<div {{ Attributes.Merge(M{"class": "alert alert-" + Type}) }}>
    @if (Title)
        <h2>{{ Title }}</h2>
    @endif

    {{ Slot }}
</div>`,
      },
      {
        name: 'dashboard.blade',
        source: `<x-alert type="error" class="mb-4">
    <x-slot:title>Payment failed</x-slot>

    We couldn't charge {{ Customer.Name }}.
</x-alert>

<x-stat label="Revenue" :value="Revenue" money />

<x-dynamic-component :component="Widget" />`,
      },
    ],
  },
  {
    name: 'Loops',
    files: [
      {
        name: 'orders/_table.blade',
        source: `<table>
    @for (_, order := range Orders)
        <tr @class(M{"first": loop.First, "even": loop.Even})>
            <td>#{{ order.ID }}</td>
            <td>{{ order.Customer }}</td>
            <td>{{ cond(order.Paid(), "Paid", "Due") }}</td>
        </tr>
    @empty
        <tr><td>No orders yet</td></tr>
    @endfor
</table>

@each("products._row", Products, "product", "products._empty")`,
      },
    ],
  },
  {
    name: 'Conditions',
    files: [
      {
        name: 'orders/show.blade',
        source: `@auth
    Signed in as {{ user().Name }}
@endauth

@if (Order.Total > 10000)
    <span class="badge">Large order</span>
@elseif (Order.Total == 0)
    <span class="badge">Free</span>
@endif

@switch (Order.Status)
    @case ("shipped", "delivered")
        On its way
    @case ("cancelled")
        Cancelled
    @default
        Processing
@endswitch`,
      },
    ],
  },
  {
    name: 'Forms',
    files: [
      {
        name: 'orders/edit.blade',
        source: `<form method="POST" action="{{ route("orders.update", "order", Order.ID) }}">
    @csrf
    @method("PUT")

    <input name="customer" value="{{ old("customer", Order.Customer) }}">
    @error("customer")
        <p class="error">{{ message }}</p>
    @enderror

    <input type="checkbox" name="gift" @checked(Order.Gift)>

    <button @disabled(Order.Locked)>Save</button>
</form>`,
      },
    ],
  },
  {
    name: 'Stacks',
    files: [
      {
        name: 'components/chart.blade',
        source: `<canvas {{ Attributes }}></canvas>

@once
    @push("scripts")
        <script src="/charts.js"><\/script>
    @endpush
@endonce

@push("styles")
    <style>canvas { width: 100%; }</style>
@endpush`,
      },
      {
        name: 'reports.blade',
        source: `@extends("layouts.app")

@section("content")
    <x-chart id="sales" />
    <x-chart id="refunds" />

    @fragment("totals")
        <p>{{ printf("$%.2f", Total / 100.0) }}</p>
    @endfragment
@endsection`,
      },
    ],
  },
  {
    name: 'Extensions',
    files: [
      {
        name: 'products/_row.blade',
        source: `@inject("stock", "Stock")

<tr>
    <td>{{ Product.Name }}</td>
    <td>@money(Product.Price)</td>
    <td>{{ OrderStatus.Label(Product.Status) }}</td>
    <td>
        @lowstock(Product)
            <strong>{{ stock.Left(Product) }} left</strong>
        @else
            In stock
        @endlowstock
    </td>
</tr>`,
      },
    ],
  },
]

const active = ref(0)
const example = computed(() => examples[active.value])

const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

// A small highlighter for Blade: echoes, directives, component tags, and
// strings, so the showcase needs no runtime dependency.
const highlight = (source: string) =>
  escape(source).replace(
    /(\{\{--[\s\S]*?--\}\}|\{\{|\}\}|\{!!|!!\})|(@[a-zA-Z]+)|(&lt;\/?x-[a-zA-Z0-9:.-]+)|("[^"\n]*")/g,
    (match, echo, directive, tag, string) => {
      const kind = echo ? 'echo' : directive ? 'directive' : tag ? 'tag' : 'string'
      return `<span class="tok-${kind}">${match}</span>`
    },
  )
</script>

<template>
  <section class="blade-showcase" aria-label="Blade examples">
    <div class="blade-showcase__tabs" role="tablist">
      <button
        v-for="(item, i) in examples"
        :key="item.name"
        role="tab"
        :aria-selected="active === i"
        :class="{ active: active === i }"
        @click="active = i"
      >
        {{ item.name }}
      </button>
    </div>
    <div class="blade-showcase__files" :class="{ 'blade-showcase__files--pair': example.files.length > 1 }">
      <figure v-for="file in example.files" :key="file.name">
        <figcaption><span class="dot"></span>resources/views/{{ file.name }}</figcaption>
        <pre><code v-html="highlight(file.source)"></code></pre>
      </figure>
    </div>
  </section>
</template>
