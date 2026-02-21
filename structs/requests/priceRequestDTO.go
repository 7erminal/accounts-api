package requests

type GetCostRequestDTO struct {
	OrderId       int64
	StartLocation string
	EndLocation   string
}
