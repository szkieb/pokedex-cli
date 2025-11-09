package main

import "fmt"

func commandInspect(cfg *config, pokemonName string) error {
	if len(pokemonName) == 0 {
		fmt.Println("no pokemon specified")
		return nil
	}

	pkmnDetails, ok := cfg.pokedex[pokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Println("Name:", pkmnDetails.Name)
	fmt.Println("Height:", pkmnDetails.Height)
	fmt.Println("Weight:", pkmnDetails.Weight)
	fmt.Println("Stats:")
	for _, stat := range pkmnDetails.Stats {
		fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, pokeType := range pkmnDetails.Types {
		fmt.Println("  -", pokeType.Type.Name)
	}

	return nil
}
