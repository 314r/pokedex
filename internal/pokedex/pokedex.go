package pokedex

import (
	"errors"
	"fmt"

	"github.com/314r/pokedexcli/internal/models"
)

type Pokedex struct {
	entries map[string]models.ApiPokemon
}

func NewPokedex() *Pokedex {
	p := &Pokedex{
		entries: make(map[string]models.ApiPokemon),
	}
	return p
}

func (p *Pokedex) AddToPokedex(pokemon models.ApiPokemon) {
	p.entries[pokemon.Name] = pokemon
}

func (p *Pokedex) Inspect(name string) error {
	entry, exists := p.entries[name]
	if !exists {
		return errors.New("you have not caught that pokemon")
	}
	fmt.Println("Name:", entry.Name)
	fmt.Println("Height:", entry.Height)
	fmt.Println("Weight:", entry.Weight)
	fmt.Println("Stats:")
	for _, stat := range entry.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range entry.Types {
		fmt.Println("  -", typeInfo.Type.Name)
	}
	return nil

}

func (p *Pokedex) ListAll() error {
	for _, entry := range p.entries {
		fmt.Println(entry.Name)
	}
	return nil
}
