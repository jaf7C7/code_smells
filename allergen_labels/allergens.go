package allergens

import (
	"encoding/json"
	"io"
	"slices"
	"strings"
)

var allergenIn = map[string]string{
	"butter":      "milk",
	"cheese":      "milk",
	"egg":         "eggs",
	"mayonnaise":  "eggs",
	"milk":        "milk",
	"peanut":      "peanuts",
	"prawns":      "crustaceans",
	"soy sauce":   "soya",
	"walnut":      "nuts",
	"wheat flour": "gluten",
}

type Dish struct {
	Name        string   `json:"name"`
	Ingredients []string `json:"ingredients"`
}

func Load(r io.Reader) ([]Dish, error) {
	var dishes []Dish
	if err := json.NewDecoder(r).Decode(&dishes); err != nil {
		return nil, err
	}
	return dishes, nil
}

func Allergens(d Dish) []string {
	var found []string
	for _, ingredient := range d.Ingredients {
		allergen, ok := allergenIn[strings.ToLower(ingredient)]
		if ok && !slices.Contains(found, allergen) {
			found = append(found, allergen)
		}
	}
	slices.Sort(found)
	return found
}

func Label(d Dish) string {
	allergens := Allergens(d)
	if len(allergens) == 0 {
		return d.Name + ": no listed allergens"
	}
	return d.Name + ": contains " + strings.Join(allergens, ", ")
}

func SafeFor(dishes []Dish, allergen string) []string {
	var names []string
	for _, d := range dishes {
		if !slices.Contains(Allergens(d), allergen) {
			names = append(names, d.Name)
		}
	}
	return names
}
