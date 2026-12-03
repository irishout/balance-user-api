package service

import (
	"fmt"
	"math/big"
)

func convertBalance(amount int64, rate *big.Rat) (int64, error) {
	amountRat := big.NewRat(amount, 1)

	res := new(big.Rat).Mul(amountRat, rate)

	quotient, remainder := new(big.Int).QuoRem(res.Num(), res.Denom(), new(big.Int))

	twiceRemainder := new(big.Int).Mul(remainder, big.NewInt(2))
	if twiceRemainder.Cmp(res.Denom()) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}

	if quotient.IsInt64() {
		return quotient.Int64(), nil
	}
	return 0, fmt.Errorf("int64 overflow")
}
