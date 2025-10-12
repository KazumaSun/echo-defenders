package data

import (
	"math/rand"

	"app/internal/game"
)

type Upgrade struct {
	Name   string
	Effect func(*game.Player)
}

func RandomUpgrade() Upgrade {
	upgrades := []Upgrade{
		{"攻撃力+10%", func(p *game.Player) { p.Attack = int(float64(p.Attack) * 1.1) }},
		{"範囲+1", func(p *game.Player) { p.Range += 1 }},
	}
	return upgrades[rand.Intn(len(upgrades))]
}
