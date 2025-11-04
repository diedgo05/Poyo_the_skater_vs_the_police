package main

import "github.com/hajimehoshi/ebiten/v2"

// Define un agujero en el nivel
type Hole struct {
	x float64 // Posición X de inicio
	w float64 // Ancho del agujero
}

// Player representa al pollo en patineta
type Player struct {
	x, y      float64
	vx, vy    float64
	w, h      float64
	onGround  bool
	facingDir int // -1 left, 1 right
	alive     bool

	respawnTimer float64 // Contador para reaparecer
	lives        int     // Contador de vidas
}

// Enemy representa al cerdo policía
type Enemy struct {
	x, y  float64
	w, h  float64
	alive bool

	// Estado de movimiento y reaparición
	vy           float64 // Para la gravedad al caer
	onGround     bool
	dir          float64 // Dirección de patrulla (-1 o 1)
	patrolMinX   float64 // Límite izquierdo
	patrolMaxX   float64 // Límite derecho
	respawnTimer float64 // Contador para reaparecer
}

type Resources struct {
	playerIdle  *ebiten.Image
	playerLeft  *ebiten.Image
	playerRight *ebiten.Image
	playerDead  *ebiten.Image

	enemyIdle  *ebiten.Image
	enemyLeft  *ebiten.Image
	enemyRight *ebiten.Image
	enemyDead  *ebiten.Image
	// gameOver *ebiten.Image

	levelMap *ebiten.Image

	soundPoyoJump   []byte
	soundPoyoDeath  []byte
	soundEnemyStomp []byte
	soundEnemyDeath []byte
}

// Constructor para el Enemigo
func NewEnemy(spawnX float64, patrolRange float64) *Enemy {
	minX := spawnX - patrolRange
	if minX < 0 {
		minX = 0
	}
	maxX := spawnX + patrolRange

	return &Enemy{
		x:            spawnX,
		y:            groundY - spriteSize,
		w:            spriteSize,
		h:            spriteSize,
		alive:        true,
		dir:          1,
		patrolMinX:   minX,
		patrolMaxX:   maxX,
		respawnTimer: 0,
		onGround:     true,
	}
}

