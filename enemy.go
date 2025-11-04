package main

// Esta función se llama 60 veces por segundo desde game.go
func (g *Game) updateEnemies(dt float64, game *Game) {
	for i := len(g.enemies) - 1; i >= 0; i-- {
		e := g.enemies[i]

		// Lógica de reaparición
		if !e.alive {
			e.respawnTimer -= dt
			if e.respawnTimer <= 0 {
				g.enemies = append(g.enemies[:i], g.enemies[i+1:]...)
			}
			continue 
		}

		// Lógica de Caída 
		if g.isPointOverHole(e.x + e.w/2) {
			e.onGround = false
			e.vy += 0.25 // Gravedad
			e.y += e.vy
		} else {
			if !e.onGround {
				e.vy += 0.25
				e.y += e.vy
			}

			if e.y+e.h >= groundY && e.vy >= 0 {
				e.y = groundY - e.h
				e.vy = 0
				e.onGround = true
			}

			// Lógica de Patrulleo 
			if e.onGround {
				e.x += e.dir * 1.5 // Movimiento

				if e.patrolMinX < 0 {
					e.patrolMinX = 0
				}
				if e.patrolMaxX > g.levelW {
					e.patrolMaxX = g.levelW
				}

				if e.x < e.patrolMinX {
					e.dir = 1
					e.x = e.patrolMinX
				}
				if e.x > e.patrolMaxX {
					e.dir = -1
					e.x = e.patrolMaxX
				}
			}
		}

		// Muerte por caída
		if e.y > g.levelH+50 {
			e.alive = false
			e.respawnTimer = 5.0 
			select {
			case g.soundCh <- "enemy_death":
			default:
			}
			continue
		}

		// Lógica de Colisión con el Jugador 
		if g.player.alive && rectsOverlap(g.player.x, g.player.y, g.player.w, g.player.h, e.x, e.y, e.w, e.h) {
			// Poyo asesina al enemigo?
			if g.player.vy > 0 && (g.player.y+g.player.h) < (e.y+e.h/2) {
				e.alive = false
				e.respawnTimer = 2.0
				g.player.vy = -3.0
				g.enemiesKilled++

				select {
				case g.soundCh <- "enemy_stomp":
				default:
				}
			} else {
				// Tocado por el lado, poyo muere 
				g.player.lives--
				g.player.alive = false
				g.player.respawnTimer = 3.0

				select {
				case g.soundCh <- "poyo_death":
				default:
				}
			}
		}
	}
}

