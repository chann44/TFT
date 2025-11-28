package types

type UserToken struct {
	Name       string
	Symbol     string
	Price      float64
	Balance    float64
	BalanceUSD float64
}

type UsertokenList []UserToken
