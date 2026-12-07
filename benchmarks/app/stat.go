package app

import (
	"context"
	"strconv"

	blade "github.com/WendellAdriel/laravel-go-blade"
)

type Stat struct {
	blade.Component
	Label   string `prop:"label,required"`
	Value   int    `prop:"value"`
	Money   bool   `prop:"money"`
	Display string `prop:"-"`
}

func (s *Stat) Mount(context.Context) error {
	s.Display = strconv.Itoa(s.Value)
	if s.Money {
		s.Display = Money(s.Value)
	}

	return nil
}
