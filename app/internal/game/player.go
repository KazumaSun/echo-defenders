package game

import (
	"math"
)

// ===============================
// Player構造体
// ===============================
type Player struct {
	X           float64 `json:"x"`           // 位置
	Y           float64 `json:"y"`           // 位置
	HP          int     `json:"hp"`          // 体力
	Attack      int     `json:"attack"`      // 攻撃力
	Range       float64 `json:"range"`       // 攻撃範囲
	Cooldown    float64 `json:"cooldown"`    // 攻撃間隔(秒)
	CooldownNow float64 `json:"cooldownNow"` // 現在のクールタイム
	Level       int     `json:"level"`       // 育成レベル
	Target      *Enemy  `json:"-"`           // 現在のターゲット（JSONには含めない）
}

// ===============================
// 初期化
// ===============================
func NewPlayer(x, y float64) *Player {
	return &Player{
		X:           x,
		Y:           y,
		HP:          100,
		Attack:      10,
		Range:       100,
		Cooldown:    1.0,
		CooldownNow: 0,
		Level:       1,
	}
}

// ===============================
// 更新処理（攻撃など）
// ===============================
func (p *Player) Update(enemies []*Enemy) {
	// クールダウン経過を更新
	if p.CooldownNow > 0 {
		p.CooldownNow -= 1.0 / 60.0 // フレーム換算
		return
	}

	// 攻撃対象を探索
	var target *Enemy
	minDist := 999999.0
	for _, e := range enemies {
		d := math.Hypot(e.X-p.X, e.Y-p.Y)
		if d < p.Range && d < minDist {
			minDist = d
			target = e
		}
	}

	// 攻撃処理
	if target != nil {
		target.HP -= p.Attack
		p.CooldownNow = p.Cooldown
		p.Target = target
	}
}
