package model

type CalculationResult struct {
	OrderAmount int         `json:"orderAmount"`
	TotalItems  int         `json:"totalItems"`
	TotalPacks  int         `json:"totalPacks"`
	Packs       map[int]int `json:"packs"`
}
