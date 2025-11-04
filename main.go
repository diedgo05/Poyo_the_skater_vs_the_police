package main

import (
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)


const (
	screenW    = 640
	screenH    = 375 // Ajustado a la altura de tu mapa
	spriteSize = 57 // Tamaño de los sprites 
	groundY    = 207 // El suelo del mapa
)

func main() {
	// Inicializa el generador de números aleatorios (para spawn de enemigos)  
	rand.Seed(time.Now().UnixNano())

	game := NewGame()

	// Cierra los canales de forma segura al salir
	defer func() {
		// Envía la señal de "parar" al consumidor de sonido
		close(game.stopCh)
	}()

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("EL POYO FLIPADOR DE COLORES QUE VA EN UN SKATE")
	ebiten.SetFullscreen(false)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}

