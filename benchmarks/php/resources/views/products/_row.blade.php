<tr>
    <td>{{ $product->sku }}</td>
    <td>{{ $product->name }}</td>
    <td>@lowstock($product) <strong>{{ $product->stock }}</strong> @else {{ $product->stock }} @endlowstock</td>
    <td>@money($product->price)</td>
</tr>
