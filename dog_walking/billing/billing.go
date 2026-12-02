package billing

import (
	"fmt"

	"dog_walking/util"
)

const (
	pencePerWalk         = 1500
	regularWalks         = 10
	regularDiscountPence = 200
)

func Invoice(owner string, walks int) string {
	price := pencePerWalk
	if walks >= regularWalks {
		price -= regularDiscountPence
	}
	return fmt.Sprintf("%s: %s, %s", owner, util.Plural(walks, "walk"), util.FormatPence(walks*price))
}
