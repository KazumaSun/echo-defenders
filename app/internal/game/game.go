package game

// Game はメインのゲーム構造体
type Game struct {
	Players []*Player `json:"players"`
	Enemies []*Enemy  `json:"enemies"`
	Width   int       `json:"width"`
	Height  int       `json:"height"`
	Score   int       `json:"score"`
	Wave    int       `json:"wave"`
}

// GameState はクライアントに送信するゲーム状態
type GameState struct {
	Players []*Player `json:"players"`
	Enemies []*Enemy  `json:"enemies"`
	Score   int       `json:"score"`
	Wave    int       `json:"wave"`
}

// NewGame は新しいゲームインスタンスを作成する
func NewGame(width, height int) *Game {
	return &Game{
		Players: make([]*Player, 0),
		Enemies: make([]*Enemy, 0),
		Width:   width,
		Height:  height,
		Score:   0,
		Wave:    1,
	}
}

// Update はゲームの状態を更新する
func (g *Game) Update() {
	// プレイヤーユニットの更新
	for _, player := range g.Players {
		player.Update(g.Enemies)
	}

	// 敵の更新（移動処理など）
	for i := len(g.Enemies) - 1; i >= 0; i-- {
		enemy := g.Enemies[i]
		enemy.Update()

		// HPが0以下の敵を削除
		if enemy.HP <= 0 {
			g.Score += 10
			g.Enemies = append(g.Enemies[:i], g.Enemies[i+1:]...)
		}
	}
}

// PlacePlayer はプレイヤーユニットを配置する
func (g *Game) PlacePlayer(x, y float64) {
	player := NewPlayer(x, y)
	g.Players = append(g.Players, player)
}

// SpawnEnemy は敵を生成する
func (g *Game) SpawnEnemy(x, y float64) {
	enemy := &Enemy{
		X:     x,
		Y:     y,
		HP:    50,
		Speed: 1.0,
	}
	g.Enemies = append(g.Enemies, enemy)
}

// GetState はクライアントに送信する状態を取得する
func (g *Game) GetState() *GameState {
	return &GameState{
		Players: g.Players,
		Enemies: g.Enemies,
		Score:   g.Score,
		Wave:    g.Wave,
	}
}
