package pokedex

type Pokemon struct {
	name string
}

type Pokedex struct {
	entries map[string]Pokemon
}

func NewPokedex() *Pokedex {
	p := &Pokedex{
		entries: make(map[string]Pokemon),
	}
	return p
}

func (p *Pokedex) AddToPokedex(name string) {
	newEntry := Pokemon{
		name: name,
	}
	p.entries[name] = newEntry
}
