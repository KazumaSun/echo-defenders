package game

type Unit struct {
	X, Y     float64
	HP       int
	Attack   int
	Range    float64
	Cooldown float64
	Timer    float64
	Target   *Enemy
}
