# Poyo_the_skater_vs_the_police

A 2D side-scrolling platformer game built with Go and the Ebitengine. Take control of "Poyo Skater," a skateboarding chicken, as you navigate a city level, stomp on pig cops, and avoid falling into pits.

This project was built to demonstrate complex concurrency patterns in Go within a real-world application.

Key Features

Classic Platforming: Run, jump, and skate through a long, scrolling level.

Game States: A complete game loop with "Playing," "Game Over," and "Win" states.

Life System: Start with 3 lives and lose them by falling or getting hit.

Dynamic Spawning: Enemies are spawned dynamically at random locations during gameplay.

Scrolling Camera: The camera follows the player across the large level map.

Sound System: Sound effects are implemented for jumping, collisions, and death.

HUD: On-screen display for Lives, Enemies Killed, and total Enemies on screen.

Concurrency Patterns Implemented

This project heavily utilizes Go's concurrency primitives to manage tasks efficiently and safely.

1. Worker Pool (Fan-out/Fan-in) with sync.WaitGroup and sync.Mutex

Location: resources.go, concurrency.go

Purpose: To load all game assets (sprites and sounds) concurrently at startup, significantly reducing loading time.

How it works:

Fan-out: A pool of 4 worker goroutines is created.

Jobs: A channel (jobsCh) is populated with all the assets that need to be loaded.

sync.Mutex: A mutex (resMu) is used to protect the shared game.res struct, preventing data races as multiple workers try to assign loaded assets simultaneously.

Fan-in: A sync.WaitGroup (loadWg) blocks the main goroutine (in NewGame) until all asset-loading workers have completed their jobs (Done()), ensuring the game doesn't start until all resources are ready.

2. Producer-Consumer Pattern (using Channels)

Location: concurrency.go, game.go, enemy.go

Purpose: To decouple sound events from the main game logic, allowing for a clean and non-blocking audio system.

How it works:

Producer: The main game logic (in game.go and enemy.go) "produces" sound events by sending a string (e.g., "poyo_jump", "enemy_stomp") to a buffered channel (soundCh) when an action occurs.

Consumer: A single, dedicated goroutine (soundEventConsumer) runs in parallel. It loops indefinitely, "consuming" events from the soundCh and playing the corresponding audio. This ensures that the game logic never has to wait for a sound to finish playing.

How to Run

Make sure you have Go installed (Go 1.24+ recommended).

Clone the repository:

git clone [text](https://github.com/diedgo05/Poyo_the_skater_vs_the_police.git)


Navigate to the project directory:

cd skater_poyo


Download the Ebitengine dependencies:

go mod tidy


Run the game:

go run .


To check for data races (and prove the sync.Mutex works):

go run . -race
