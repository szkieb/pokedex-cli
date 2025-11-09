# Pokedex (CLI)

A small command-line Pokedex that queries the public PokeAPI (https://pokeapi.co) and provides a REPL interface to browse location areas and Pokemon.

## Overview

This project is a simple interactive CLI that lets you:

- List location areas (`map`, `mapb`).
- Explore location areas for Pokemon (`explore`).
- Inspect and catch Pokemon (`inspect`, `catch`).
- View your caught Pokemon (`pokedex`).

The application uses an `internal/api` client that wraps HTTP requests and a simple in-memory cache.

## Build

Requires Go 1.20+ (or a reasonably recent Go version).

From the project root:

```bash
go build ./...
```

This will build the project.

## Run

Run the produced binary or use `go run`:

```bash
go run .
```

You will be dropped into an interactive REPL prompt:

```
Pokedex >
```

## Commands

- `map` - Show the next page of 20 location areas.
- `mapb` - Show the previous page of 20 location areas.
- `explore <area_name>` - Explore a location area to list Pokemon found there.
- `inspect` - Inspect a Pokemon (details prompted in REPL).
- `catch` - Catch a Pokemon (adds to local pokedex map).
- `pokedex` - List all caught Pokemon.
- `help` - Prints descriptions for commands.
- `exit` - Exit the REPL.

## Configuration

The application creates an `api.Client` with a default timeout and cache TTL in `main.go`:

```go
client := api.NewClient(5*time.Second, 5*time.Minute)
cfg := &config{client: client, pokedex: map[string]api.PokemonResponse{}}
```

`config` holds the API client, next/previous pagination URLs, and the local `pokedex` map.

## Troubleshooting

- Network/API errors: the client returns errors when the upstream API is unavailable or responds with non-2xx status codes. Check your network and the PokeAPI status.

## Notes and Possible Next Steps

- Add unit tests for the `internal/api` client using an HTTP test server.
- Update the CLI to support the "up" arrow to cycle through previous commands
- Allow for pokemon that are caught to evolve after a set amount of time
- Persist a user's Pokedex to disk so they can save progress between sessions
- Use the PokeAPI to make exploration more interesting. For example, rather than typing the - - names of areas, maybe you are given choices of areas and just type "left" or "right"
- Random encounters with wild pokemon

## License

MIT
