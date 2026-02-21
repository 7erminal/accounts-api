package requests

type UpdateAccountRequestDTO struct {
	CreditUserID int64
	DebitUserID  int64
	Amount       float32
}
