package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"sync" 
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// GameState define los estados del juego
type GameState int

const (
	GameStatePlay GameState = iota
	GameStateOver
	GameStateWin
)

// Game contiene el estado del juego
type Game struct {
	player Player
	res    Resources

	enemies    []*Enemy
	levelHoles []Hole

	cameraX float64
	cameraY float64
	levelW  float64
	levelH  float64

	enemySpawnTimer time.Duration

	// Mecanismos de sincronización
	// (Usadas por los archivos 'resources' y 'concurrency')
	resMu  sync.Mutex
	loadWg sync.WaitGroup

	soundCh chan string
	stopCh  chan struct{}

	// Estados y contador de enemigos asesinados
	state         GameState
	enemiesKilled int
	winMessage    string

	// Audio Context para la reproducción de sonidos
	audioCtx *audio.Context
}

// NewGame inicializa el estado del juego
func NewGame() *Game {
	g := &Game{
		player:  Player{x: 100, y: 200, w: spriteSize, h: spriteSize, facingDir: 1, alive: true, lives: 3},
		cameraX: 0,
		cameraY: 0,
		levelHoles: []Hole{
			{x: 510, w: 48},
			{x: 1534, w: 47},
			{x: 2046, w: 47},
			{x: 2558, w: 47},
			{x: 3070, w: 47},
			{x: 3598, w: 47},
		},
		enemies:         make([]*Enemy, 0),
		enemySpawnTimer: 2 * time.Second,

		soundCh: make(chan string, 32),
		stopCh:  make(chan struct{}),

		state:         GameStatePlay,
		enemiesKilled: 0,
		winMessage:    "¡GANASTE!",

		audioCtx: audio.NewContext(44100),
	}

	// Llama a 'loadResources' (que ahora usa concurrencia interna)
	g.loadResources() 

	// Inicia el consumidor de sonido (concurrency.go)
	go g.soundEventConsumer()

	return g
}

// resetGame reinicia el estado para volver a jugar
func (g *Game) resetGame() {
	g.player = Player{x: 100, y: 200, w: spriteSize, h: spriteSize, facingDir: 1, alive: true, lives: 3}
	g.enemies = make([]*Enemy, 0)
	g.cameraX = 0
	g.enemiesKilled = 0
	g.enemySpawnTimer = 2 * time.Second
	g.state = GameStatePlay
	log.Println("Juego reseteado.")
}

// isPointOverHole comprueba si una coordenada X está sobre un agujero
func (g *Game) isPointOverHole(x float64) bool {
	for _, hole := range g.levelHoles {
		if x > hole.x && x < (hole.x+hole.w) {
			return true
		}
	}
	return false
}

// updatePlayer maneja la lógica del jugador
func (g *Game) updatePlayer(dt float64) {
	if !g.player.alive {
		// Lógica de reaparición
		g.player.respawnTimer -= dt
		if g.player.respawnTimer <= 0 {
			if g.player.lives > 0 {
				g.player.alive = true
				g.player.x = 100
				g.player.y = 200
				g.player.vy = 0
			} else {
				g.state = GameStateOver
				log.Println("Estado del juego: GAME OVER")
			}
		}
		return 
	}

	// Controles
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.player.vx = -2.5
		g.player.facingDir = -1
	} else if ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.player.vx = 2.5
		g.player.facingDir = 1
	} else {
		g.player.vx = 0
	}

	// Salto
	if (ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyUp)) && g.player.onGround {
		g.player.vy = -6.0 
		g.player.onGround = false

		// Cuando salta, se vuelve un productor 
		select {
		case g.soundCh <- "poyo_jump":
		default:
		}
	}

	// Física (Gravedad)
	g.player.vy += 0.25
	g.player.x += g.player.vx
	g.player.y += g.player.vy

	// Colisión con agujeros
	if g.isPointOverHole(g.player.x + g.player.w/2) {
		g.player.onGround = false
	} else {
		// Colisión con suelo
		if g.player.y+g.player.h >= groundY && g.player.vy >= 0 {
			g.player.y = groundY - g.player.h
			g.player.vy = 0
			g.player.onGround = true
		}
	}

	// Muerte por caída
	if g.player.y > g.levelH+50 {
		g.player.lives--
		g.player.alive = false
		g.player.respawnTimer = 2.0
		select {
		case g.soundCh <- "poyo_death":
		default:
		}
		log.Printf("El jugador se ha caído. Vidas restantes: %d", g.player.lives)
	}

	// Límites del Nivel
	if g.player.x < 0 {
		g.player.x = 0
	}
	// Comprobar si ganó
	if g.player.x+g.player.w >= g.levelW {
		g.player.x = g.levelW - g.player.w
		g.state = GameStateWin
		log.Println("Estado del juego: GANASTE")
	}
}

// updateEnemySpawner maneja la creación de nuevos enemigos
func (g *Game) updateEnemySpawner(dt time.Duration) {
	g.enemySpawnTimer -= dt
	if g.enemySpawnTimer <= 0 {
		spawnX := 100 + rand.Float64()*(g.levelW-200)
		patrolRange := 100 + rand.Float64()*100

		if !g.isPointOverHole(spawnX) {
			g.enemies = append(g.enemies, NewEnemy(spawnX, patrolRange))
			log.Printf("¡NUEVO ENEMIGO! Creado en %.2f", spawnX)
		}
		g.enemySpawnTimer = (2 + time.Duration(rand.Intn(2))) * time.Second
	}
}

// updatePlay contiene la lógica principal del juego
func (g *Game) updatePlay() {
	dt := 1.0 / 60.0
	dtDuration := time.Duration(dt * float64(time.Second))

	g.updatePlayer(dt)
	g.updateEnemies(dt, g) 
	g.updateEnemySpawner(dtDuration)

	// Actualizar la cámara
	g.cameraX = g.player.x - (screenW / 2)
	if g.cameraX < 0 {
		g.cameraX = 0
	}
	if g.cameraX > g.levelW-screenW {
		g.cameraX = g.levelW - screenW
	}
	g.cameraY = 0
}

// Update maneja la lógica del juego
func (g *Game) Update() error {
	switch g.state {
	case GameStatePlay:
		g.updatePlay()

	case GameStateOver:
		if ebiten.IsKeyPressed(ebiten.KeyEnter) {
			g.resetGame()
		}

	case GameStateWin:
		if ebiten.IsKeyPressed(ebiten.KeyEnter) {
			g.resetGame()
		}
	}
	return nil
}

// drawPlay dibuja la escena principal del juego
func (g *Game) drawPlay(screen *ebiten.Image) {
	// 1. Dibuja el mapa
	mapOpts := &ebiten.DrawImageOptions{}
	mapOpts.GeoM.Translate(-g.cameraX, -g.cameraY)
	screen.DrawImage(g.res.levelMap, mapOpts)

	// 2. Dibujar jugador
	if g.player.alive || int(g.player.respawnTimer*10)%9 == 0 {
		pOpts := &ebiten.DrawImageOptions{}
		pOpts.GeoM.Translate(g.player.x-g.cameraX, g.player.y-g.cameraY)
		var playerImg *ebiten.Image
		if !g.player.alive {
			playerImg = g.res.playerDead
		} else if g.player.vx < 0 {
			playerImg = g.res.playerLeft
		} else if g.player.vx > 0 {
			playerImg = g.res.playerRight
		} else {
			playerImg = g.res.playerIdle
		}
		if playerImg != nil {
			screen.DrawImage(playerImg, pOpts)
		}
	}

	// 3. Dibujar TODOS los enemigos
	for _, e := range g.enemies {
		if e.alive || int(e.respawnTimer*10)%2 == 0 {
			eOpts := &ebiten.DrawImageOptions{}
			eOpts.GeoM.Translate(e.x-g.cameraX, e.y-g.cameraY)

			var enemyImg *ebiten.Image
			if !e.alive {
				enemyImg = g.res.enemyDead
			} else if e.dir < 0 {
				enemyImg = g.res.enemyLeft
			} else {
				enemyImg = g.res.enemyRight
			}

			if enemyImg != nil {
				screen.DrawImage(enemyImg, eOpts)
			}
		}
	}

	// 4. HUD (contadores)
	hudMsg := fmt.Sprintf("VIDAS: %d | MUERTES: %d | ENEMIGOS: %d", g.player.lives, g.enemiesKilled, len(g.enemies))
	ebitenutil.DebugPrintAt(screen, hudMsg, 8, 8)
}

// drawGameOver dibuja la pantalla de Game Over
func (g *Game) drawGameOver(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 0, 180})

	line1 := "GAME OVER"
	line2 := "Presiona 'Enter' para"
	line3 := "intentar de nuevo."

	x1 := (screenW - len(line1)*8) / 2
	x2 := (screenW - len(line2)*8) / 2
	x3 := (screenW - len(line3)*8) / 2
	y := (screenH - 13*3) / 2

	ebitenutil.DebugPrintAt(screen, line1, x1, y)
	ebitenutil.DebugPrintAt(screen, line2, x2, y+15)
	ebitenutil.DebugPrintAt(screen, line3, x3, y+30)
}

// drawWin dibuja la pantalla de "Ganaste"
func (g *Game) drawWin(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 100, 180})

	line1 := g.winMessage // "¡GANASTE!"
	line2 := "Presiona 'Enter' para"
	line3 := "volver a jugar."

	x1 := (screenW - len(line1)*8) / 2
	x2 := (screenW - len(line2)*8) / 2
	x3 := (screenW - len(line3)*8) / 2
	y := (screenH - 13*3) / 2

	ebitenutil.DebugPrintAt(screen, line1, x1, y)
	ebitenutil.DebugPrintAt(screen, line2, x2, y+15)
	ebitenutil.DebugPrintAt(screen, line3, x3, y+30)
}

// Draw maneja el dibujado en pantalla
func (g *Game) Draw(screen *ebiten.Image) {
	switch g.state {
	case GameStatePlay:
		g.drawPlay(screen)
	case GameStateOver:
		g.drawGameOver(screen)
	case GameStateWin:
		g.drawWin(screen)
	}
}

// Layout define el tamaño de la ventana virtual
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) { return screenW, screenH }