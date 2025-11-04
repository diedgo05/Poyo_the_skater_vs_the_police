package main

import (
	"image/color"
	"io"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// Worker Pool (Fan-out/Fan-in) 
type loadJob struct {
	path      string
	assetType string // "image" o "sound"
}

// loadResourcesConcurrently gestiona el pool de workers para cargar assets
func (g *Game) loadResourcesConcurrently() {
	log.Println("[Loader] Iniciando carga concurrente de assets...")

	// ASSETS Cargados
	jobs := []loadJob{
		{path: "sprites/level1.png", assetType: "image"},
		{path: "sprites/poyo_estatico.png", assetType: "image"},
		{path: "sprites/poyo_izq.png", assetType: "image"},
		{path: "sprites/poyo_der.png", assetType: "image"},
		{path: "sprites/poyo_death.png", assetType: "image"},
		{path: "sprites/poli_estatico.png", assetType: "image"},
		{path: "sprites/poli_izq.png", assetType: "image"},
		{path: "sprites/poli_der.png", assetType: "image"},
		{path: "sprites/poli_death.png", assetType: "image"},
		{path: "sounds/poyo_jump.wav", assetType: "sound"},
		{path: "sounds/poyo_death.wav", assetType: "sound"},
		{path: "sounds/enemy_stomp.wav", assetType: "sound"},
		{path: "sounds/enemy_death.wav", assetType: "sound"},
	}

	// Crear un canal de trabajos (jobs)
	numJobs := len(jobs)
	jobsCh := make(chan loadJob, numJobs)

	// (Fan-out) Iniciar los workers (goroutines)
	// Lanzamos 4 workers. Ellos competirán por los trabajos en jobsCh.
	numWorkers := 4
	g.loadWg.Add(numJobs) 
	for i := 0; i < numWorkers; i++ {
		go g.loadAssetWorker(i+1, jobsCh)
	}

	// Enviar todos los trabajos al canal
	for _, job := range jobs {
		jobsCh <- job
	}
	close(jobsCh) // Cerramos el canal

	// (Fan-in) 
	g.loadWg.Wait()
	log.Println("[Loader] ¡Todos los assets se cargaron exitosamente!")
}

func (g *Game) loadAssetWorker(id int, jobs <-chan loadJob) {
	for job := range jobs {
		log.Printf("[Worker %d] Recibió trabajo: %s", id, job.path)

		var asset interface{}
		var err error

		// lógica de I/O
		switch job.assetType {
		case "image":
			asset, err = g.loadImageAsset(job.path)
		case "sound":
			asset, err = g.loadSoundAsset(job.path)
		}

		if err == nil {
			g.resMu.Lock()
			g.assignAsset(job.path, asset)
			g.resMu.Unlock() 
		}

		g.loadWg.Done() 
	}
	log.Printf("[Worker %d] Terminó.", id)
}

func (g *Game) assignAsset(path string, asset interface{}) {
	switch path {
	// Imágenes
	case "sprites/level1.png":
		g.res.levelMap = asset.(*ebiten.Image)
		w, h := g.res.levelMap.Size()
		g.levelW = float64(w)
		g.levelH = float64(h)
	case "sprites/poyo_estatico.png":
		g.res.playerIdle = asset.(*ebiten.Image)
	case "sprites/poyo_izq.png":
		g.res.playerLeft = asset.(*ebiten.Image)
	case "sprites/poyo_der.png":
		g.res.playerRight = asset.(*ebiten.Image)
	case "sprites/poyo_death.png":
		g.res.playerDead = asset.(*ebiten.Image)
	case "sprites/poli_estatico.png":
		g.res.enemyIdle = asset.(*ebiten.Image)
	case "sprites/poli_izq.png":
		g.res.enemyLeft = asset.(*ebiten.Image)
	case "sprites/poli_der.png":
		g.res.enemyRight = asset.(*ebiten.Image)
	case "sprites/poli_death.png":
		g.res.enemyDead = asset.(*ebiten.Image)

	// Sonidos
	case "sounds/poyo_jump.wav":
		g.res.soundPoyoJump = asset.([]byte)
	case "sounds/poyo_death.wav":
		g.res.soundPoyoDeath = asset.([]byte)
	case "sounds/enemy_stomp.wav":
		g.res.soundEnemyStomp = asset.([]byte)
	case "sounds/enemy_death.wav":
		g.res.soundEnemyDeath = asset.([]byte)
	}
}

// loadImageAsset (función helper para el worker)
func (g *Game) loadImageAsset(path string) (*ebiten.Image, error) {
	img, _, err := ebitenutil.NewImageFromFile(path)
	if err != nil {
		log.Printf("ADVERTENCIA: No se pudo cargar el sprite '%s'.", path)
		// Placeholder
		placeholder := ebiten.NewImage(spriteSize, spriteSize)
		placeholder.Fill(color.RGBA{0xff, 0x00, 0xff, 0xff})
		return placeholder, nil 
	}
	return img, nil
}

func (g *Game) loadSoundAsset(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		log.Printf("ADVERTENCIA: no se pudo abrir el sonido %s: %v", path, err)
		return nil, err
	}
	defer f.Close()

	s, err := wav.DecodeWithSampleRate(g.audioCtx.SampleRate(), f)
	if err != nil {
		log.Printf("ADVERTENCIA: no se pudo decodificar el sonido %s: %v", path, err)
		return nil, err
	}
	b, err := io.ReadAll(s)
	if err != nil {
		log.Printf("ADVERTENCIA: no se pudo leer el stream %s: %v", path, err)
		return nil, err
	}
	return b, nil
}

// Productor-Consumidor (Sonido) 
// soundEventConsumer es el consumidor.
func (g *Game) soundEventConsumer() {
	log.Println("[Consumidor de Sonido] Iniciado. Esperando eventos...")
	for {
		select {
		case <-g.stopCh:
			log.Println("[Consumidor de Sonido] Detenido.")
			return

		case event := <-g.soundCh:
			log.Printf("[Consumidor de Sonido] Evento recibido: %s", event)

			var soundBytes []byte
			switch event {
			case "poyo_jump":
				soundBytes = g.res.soundPoyoJump
			case "poyo_death":
				soundBytes = g.res.soundPoyoDeath
			case "enemy_stomp":
				soundBytes = g.res.soundEnemyStomp
			case "enemy_death":
				soundBytes = g.res.soundEnemyDeath
			}

			if soundBytes != nil {
				player := g.audioCtx.NewPlayerFromBytes(soundBytes)
				player.Play()
			}
		}
	}
}

