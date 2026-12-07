package blade

import "github.com/WendellAdriel/laravel-go-blade/internal/values"

// Component is what a class component embeds, so its view can read the
// attributes and slots of its tag as Attributes, Slot, and Slots:
//
//	type Alert struct {
//		blade.Component
//		Type string `prop:"type"`
//	}
//
// A named slot, such as <x-slot:title>, also sets a field of type [Slot]
// with the slot's name, such as Title.
type Component = values.Component

// A Slot is a component's content: the default slot between its tags, or a
// named slot such as <x-slot:title>. A view displays it with {{ Slot }}.
type Slot = values.Slot

// Attributes are the HTML attributes of a component's tag, in the order the
// tag wrote them. A view writes them on an element with {{ Attributes }}.
type Attributes = values.Attributes
