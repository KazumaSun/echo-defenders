package game

import "image"

type Enemy struct {
	X     float64       `json:"x"`
	Y     float64       `json:"y"`
	HP    int           `json:"hp"`
	Path  []image.Point `json:"path"`
	Speed float64       `json:"speed"`
	Index int           `json:"index"` // 現在の経路インデックス
}

// Update は敵の状態を更新する
func (e *Enemy) Update() {
	// パスに沿って移動
	if e.Index < len(e.Path)-1 {
		target := e.Path[e.Index+1]
		dx := float64(target.X) - e.X
		dy := float64(target.Y) - e.Y

		// 正規化して移動
		dist := dx*dx + dy*dy
		if dist > 0 {
			dist = 1.0 / (dist * dist)
			e.X += dx * dist * e.Speed
			e.Y += dy * dist * e.Speed

			// 目標地点に到達したら次のポイントへ
			if dx*dx+dy*dy < e.Speed*e.Speed {
				e.Index++
			}
		}
	}
}
