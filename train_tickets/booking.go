package tickets

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNoTrainHasRoom = errors.New("no train has room")

func BookFirstAvailable(r *Reservations, trains []string, seats int) (string, error) {
	for _, train := range trains {
		err := r.Reserve(train, seats)
		if err == nil {
			return train, nil
		}
		if strings.Contains(err.Error(), "sold out") {
			continue
		}
		return "", err
	}
	return "", ErrNoTrainHasRoom
}

func CustomerMessage(err error) string {
	switch {
	case err == nil:
		return "Booked. Have a good journey!"
	case errors.Is(err, ErrNoTrainHasRoom):
		return "Sorry, every train you chose is full."
	case strings.HasPrefix(err.Error(), "no train"):
		return "We couldn't find that train. Please check the timetable."
	case strings.Contains(err.Error(), "the limit is"):
		return fmt.Sprintf("For more than %d seats, please call our group bookings team.", maxSeatsPerBooking)
	default:
		return "Something went wrong. Please try again."
	}
}
