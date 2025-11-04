package main

// loadJob define una tarea de carga para un worker
func (g *Game) loadResources() {
	g.loadResourcesConcurrently()
}

// rectsOverlap verifica AABB collision
func rectsOverlap(x1, y1, w1, h1, x2, y2, w2, h2 float64) bool {
	if x1+w1 < x2 || x2+w2 < x1 {
		return false
	}
	if y1+h1 < y2 || y2+h2 < y1 {
		return false
	}
	return true
}