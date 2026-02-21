package responses

import (
	"accounts_api/models"
)

type AccountDTO struct {
	StatusCode int
	Account    *models.Accounts
	StatusDesc string
}
