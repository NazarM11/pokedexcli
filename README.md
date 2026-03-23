PokedexCLI

PokedexCLI is a sleek, interactive command-line tool built in Go that allows you to explore the Pokémon world directly from your terminal. Navigate through different regions, discover wild Pokémon, and build your own personal Pokédex.
✨ Features

    Interactive REPL: A seamless shell-like environment for entering commands.

    Map Navigation: Explore the Pokémon world with pagination (map and mapb).

    Area Exploration: Discover which Pokémon inhabit specific locations.

    Catching System: Attempt to catch Pokémon; success depends on the Pokémon's experience level.

    Personal Pokédex: Inspect the stats (height, weight, abilities, types) of your caught Pokémon.

    In-Memory Caching: Optimized performance with a custom caching system that reduces API calls to PokéAPI.

🛠️ Installation

To run this project locally, ensure you have Go installed on your system.

    Clone the repository:

    git clone https://github.com/NazarM11/pokedexcli.git
    cd pokedexcli

    Build the application:

    go build -o pokedexcli

    Run the application:

    ./pokedexcli

🚀 Usage

Once the REPL is started, you can use the following commands:
Command	Description
help	Displays the help menu with all available commands.
map	Displays the next 20 locations in the Pokémon world.
mapb	Displays the previous 20 locations.
explore <area_name>	Lists all Pokémon found in a specific area.
catch <pokemon_name>	Attempt to catch a Pokémon and add it to your Pokédex.
inspect <pokemon_name>	View stats and details of a Pokémon you have caught.
pokedex	Lists all the Pokémon currently in your Pokédex.
exit	Closes the PokedexCLI.
🏗️ Project Structure

    main.go: The entry point that initializes the config and starts the REPL.

    repl.go: Contains the logic for the interactive prompt and command parsing.

    commands.go: Defines the command structures and the registry.

    /internal/pokeapi: A dedicated package for fetching and unmarshaling data from PokéAPI.

    /internal/pokecache: A thread-safe, interval-based cache to store API responses.

⚙️ Technical Details

    Language: Go (Golang)

    API: PokéAPI

    Caching: Custom in-memory TTL (Time-To-Live) cache to stay within API rate limits and improve responsiveness.

🤝 Contributing

Contributions are welcome! If you have ideas for new features (like Pokémon battles or leveling systems), feel free to fork the repo and submit a pull request.
