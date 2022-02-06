# open-foos

Open (source) Foosball Web App.

## Features

- Easy to create and manage events.
- Organization system provided.
- Statistics across the organization and rankings system ([ELO rating](https://en.wikipedia.org/wiki/Elo_rating_system) or rule based).
- Slick & mobile friendly user interface.
- Internationalisation support.

## Design

- [Design Doc](/docs/design.md)

## Getting Started

Dependencies:
- Golang
- MySQL

Bootstrap:
```bash
# migrate DB
./scripts/migrate.sh
```

## Development

Run locally:
```bash
./scripts/run.sh
```

## Plan

- [ ] MVP with only MonsterDYP support.
- [ ] User system and get deployed.
- [ ] Competition ready.

## License

MIT License. (c) David Zhang, 2022.
