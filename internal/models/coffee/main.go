// Package coffee defines the Coffee domain model.
package coffee

type Coffee interface {
	GetName() string
}

type coffee struct {
	name string
}

func (c coffee) GetName() string {
	return c.name
}

func From(name string) Coffee {
	return coffee{name: name}
}
