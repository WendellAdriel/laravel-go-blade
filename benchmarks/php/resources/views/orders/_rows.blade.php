<table>
    @forelse ($orders as $order)
        <tr @class(['even' => $loop->even])>
            <td><a href="/orders/{{ $order->id }}">#{{ $order->id }}</a></td>
            <td>{{ $order->customer }}</td>
            <td><x-badge :status="$order->status" /></td>
            <td>@money($order->total)</td>
        </tr>
    @empty
        <tr><td colspan="4">No orders</td></tr>
    @endforelse
</table>
