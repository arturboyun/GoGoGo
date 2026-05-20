package main

import (
	"fmt"
	"math/rand/v2"

	"github.com/eiannone/keyboard"
)

const (
	mapWidth   = 20
	mapHeight  = 10
	numPluses  = 3
	numEnemies = 2
	numWalls   = 25
)

type Pos struct {
	X, Y int
}

type GameState struct {
	player   Pos
	pluses   []Pos
	enemies  []Pos
	walls    map[Pos]bool
	score    int
	gameOver bool
	tick     int
}

func newGameState() *GameState {
	g := &GameState{
		player: Pos{X: 4, Y: 3},
		walls:  make(map[Pos]bool),
	}
	g.spawnWalls()
	for len(g.pluses) < numPluses {
		g.pluses = append(g.pluses, g.randomEmpty())
	}
	for len(g.enemies) < numEnemies {
		p := g.randomEmpty()
		if abs(p.X-g.player.X)+abs(p.Y-g.player.Y) > 5 {
			g.enemies = append(g.enemies, p)
		}
	}
	return g
}

func (g *GameState) isOccupied(p Pos) bool {
	if g.walls[p] || p == g.player {
		return true
	}
	for _, pl := range g.pluses {
		if pl == p {
			return true
		}
	}
	for _, e := range g.enemies {
		if e == p {
			return true
		}
	}
	return false
}

func (g *GameState) randomEmpty() Pos {
	for {
		p := Pos{X: rand.IntN(mapWidth), Y: rand.IntN(mapHeight)}
		if !g.isOccupied(p) {
			return p
		}
	}
}

func (g *GameState) isAdjacentToPlayer(p Pos) bool {
	dx := abs(p.X - g.player.X)
	dy := abs(p.Y - g.player.Y)
	return dx+dy <= 1
}

func (g *GameState) spawnWalls() {
	for i := 0; i < numWalls; i++ {
		for {
			p := Pos{X: rand.IntN(mapWidth), Y: rand.IntN(mapHeight)}
			if p == g.player || g.walls[p] || g.isAdjacentToPlayer(p) {
				continue
			}
			g.walls[p] = true
			break
		}
	}
}

func clearTerminal() {
	fmt.Print("\033[H\033[2J")
}

func (g *GameState) render() {
	clearTerminal()
	fmt.Println()
	fmt.Println()

	// Top border
	fmt.Print("+")
	for range mapWidth {
		fmt.Print("-")
	}
	fmt.Println("+")

	for y := range mapHeight {
		fmt.Print("|")
		for x := range mapWidth {
			p := Pos{X: x, Y: y}
			switch {
			case g.player == p:
				fmt.Print("P")
			case g.isEnemy(p):
				fmt.Print("E")
			case g.isPlus(p):
				fmt.Print("+")
			case g.walls[p]:
				fmt.Print("#")
			default:
				fmt.Print(" ")
			}
		}
		fmt.Println("|")
	}

	// Bottom border
	fmt.Print("+")
	for range mapWidth {
		fmt.Print("-")
	}
	fmt.Println("+")

	fmt.Printf("Score: %d | WASD — move, Esc — quit\n", g.score)
	if g.gameOver {
		fmt.Println("GAME OVER! An enemy caught you. Press any key...")
	}
}

func (g *GameState) isEnemy(p Pos) bool {
	for _, e := range g.enemies {
		if e == p {
			return true
		}
	}
	return false
}

func (g *GameState) isPlus(p Pos) bool {
	for _, pl := range g.pluses {
		if pl == p {
			return true
		}
	}
	return false
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sign(x int) int {
	if x > 0 {
		return 1
	}
	return -1
}

func (g *GameState) moveEnemies() {
	for i, e := range g.enemies {
		dx := g.player.X - e.X
		dy := g.player.Y - e.Y
		next := e
		moved := false
		// Try axis with greater distance first
		if abs(dx) >= abs(dy) && dx != 0 {
			c := Pos{X: e.X + sign(dx), Y: e.Y}
			if !g.walls[c] && !g.isEnemy(c) {
				next, moved = c, true
			}
		}
		if !moved && dy != 0 {
			c := Pos{X: e.X, Y: e.Y + sign(dy)}
			if !g.walls[c] && !g.isEnemy(c) {
				next, moved = c, true
			}
		}
		if !moved && dx != 0 {
			c := Pos{X: e.X + sign(dx), Y: e.Y}
			if !g.walls[c] && !g.isEnemy(c) {
				next = c
			}
		}
		g.enemies[i] = next
	}
}

func (g *GameState) handleInput(keyChar rune, key keyboard.Key) (quit bool) {
	next := g.player
	switch keyChar {
	case 'w':
		next.Y--
	case 's':
		next.Y++
	case 'a':
		next.X--
	case 'd':
		next.X++
	}
	if next.X >= 0 && next.X < mapWidth && next.Y >= 0 && next.Y < mapHeight && !g.walls[next] {
		g.player = next
		if g.isEnemy(next) {
			g.gameOver = true
		}
	}
	return key == keyboard.KeyEsc || key == keyboard.KeyCtrlC
}

func (g *GameState) gameLoop() {
	for {
		// Collect pluses
		for i, pl := range g.pluses {
			if pl == g.player {
				g.score++
				g.pluses[i] = g.randomEmpty()
			}
		}

		// Move enemies every 2 ticks
		g.tick++
		if g.tick%2 == 0 {
			g.moveEnemies()
		}

		// Check enemy collision
		for _, e := range g.enemies {
			if e == g.player {
				g.gameOver = true
			}
		}

		g.render()

		if g.gameOver {
			keyboard.GetKey()
			return
		}

		keyChar, key, err := keyboard.GetKey()
		if err != nil {
			panic(err)
		}

		if g.handleInput(keyChar, key) {
			return
		}
	}
}

func main() {
	if err := keyboard.Open(); err != nil {
		panic(err)
	}
	defer keyboard.Close()

	g := newGameState()
	g.gameLoop()
}
