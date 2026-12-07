<?php

namespace App\View\Components;

use App\Demo\Data;
use Illuminate\View\Component;

class Stat extends Component
{
    public string $display;

    public function __construct(public string $label, public int $value = 0, public bool $money = false)
    {
        $this->display = $money ? Data::money($value) : (string) $value;
    }

    public function render()
    {
        return view('components.stat');
    }
}
