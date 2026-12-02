package campsite

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

const (
	pitchPencePerNight  = 2200
	hookupPencePerNight = 450
	showerTokenPence    = 50
	firstPitch          = 1
)

var ErrPitchTaken = errors.New("pitch already booked")

type Booking struct {
	Pitch    int
	Name     string
	Nights   int
	Electric bool
}

type Campsite struct {
	pitches      int
	bookings     map[int]Booking
	shopStock    map[string]int
	shopPrices   map[string]int
	shopTakings  int
	tokensSold   int
	tokensUsed   int
	lostProperty map[string]string
}

func New(pitches int) *Campsite {
	return &Campsite{
		pitches:      pitches,
		bookings:     map[int]Booking{},
		shopStock:    map[string]int{},
		shopPrices:   map[string]int{},
		lostProperty: map[string]string{},
	}
}

func (c *Campsite) Book(b Booking) error {
	if b.Pitch < firstPitch || b.Pitch > c.pitches {
		return fmt.Errorf("no pitch %d", b.Pitch)
	}
	if _, taken := c.bookings[b.Pitch]; taken {
		return fmt.Errorf("pitch %d: %w", b.Pitch, ErrPitchTaken)
	}
	c.bookings[b.Pitch] = b
	return nil
}

func (c *Campsite) CheckOut(pitch int) (int, error) {
	b, ok := c.bookings[pitch]
	if !ok {
		return 0, fmt.Errorf("pitch %d is not booked", pitch)
	}
	delete(c.bookings, pitch)
	perNight := pitchPencePerNight
	if b.Electric {
		perNight += hookupPencePerNight
	}
	return b.Nights * perNight, nil
}

func (c *Campsite) FreePitches() []int {
	var free []int
	for pitch := firstPitch; pitch <= c.pitches; pitch++ {
		if _, taken := c.bookings[pitch]; !taken {
			free = append(free, pitch)
		}
	}
	return free
}

func (c *Campsite) Restock(item string, quantity, pricePence int) {
	c.shopStock[item] += quantity
	c.shopPrices[item] = pricePence
}

func (c *Campsite) Sell(item string, quantity int) error {
	if c.shopStock[item] < quantity {
		return fmt.Errorf("only %d %s left", c.shopStock[item], item)
	}
	c.shopStock[item] -= quantity
	c.shopTakings += quantity * c.shopPrices[item]
	return nil
}

func (c *Campsite) ShopTakings() int {
	return c.shopTakings
}

func (c *Campsite) BuyShowerTokens(n int) int {
	c.tokensSold += n
	return n * showerTokenPence
}

func (c *Campsite) UseShowerToken() error {
	if c.tokensUsed == c.tokensSold {
		return errors.New("no shower tokens left")
	}
	c.tokensUsed++
	return nil
}

func (c *Campsite) HandIn(item, foundAt string) {
	c.lostProperty[item] = foundAt
}

func (c *Campsite) Claim(item string) (string, bool) {
	foundAt, ok := c.lostProperty[item]
	delete(c.lostProperty, item)
	return foundAt, ok
}

func (c *Campsite) LostProperty() []string {
	return slices.Sorted(maps.Keys(c.lostProperty))
}
