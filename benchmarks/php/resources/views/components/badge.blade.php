@props(['status' => 'pending'])
<span @class(['badge', 'badge-green' => $status == 'paid' || $status == 'shipped', 'badge-red' => $status == 'cancelled'])>{{ \App\Demo\Data::label($status) }}</span>
