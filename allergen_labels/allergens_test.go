package allergens_test

import (
	"os"
	"slices"
	"testing"

	allergens "allergen_labels"
)

func loadDishes(t *testing.T) []allergens.Dish {
	t.Helper()
	f, err := os.Open("testdata/dishes.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dishes, err := allergens.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	return dishes
}

func TestListsEachAllergenOnceInAlphabeticalOrder(t *testing.T) {
	dishes := loadDishes(t)
	got := allergens.Allergens(dishes[2])
	if want := []string{"gluten", "milk"}; !slices.Equal(got, want) {
		t.Errorf("Allergens = %v, want %v", got, want)
	}
}

func TestIngredientNamesAreMatchedWhateverTheirCase(t *testing.T) {
	dishes := loadDishes(t)
	got := allergens.Allergens(dishes[3])
	if want := []string{"eggs", "gluten", "milk", "nuts"}; !slices.Equal(got, want) {
		t.Errorf("Allergens = %v, want %v", got, want)
	}
}

func TestLabelListsTheAllergens(t *testing.T) {
	dishes := loadDishes(t)
	got := allergens.Label(dishes[0])
	if want := "Pad thai: contains crustaceans, eggs, peanuts, soya"; got != want {
		t.Errorf("Label = %q, want %q", got, want)
	}
}

func TestLabelSaysWhenThereAreNoAllergens(t *testing.T) {
	dishes := loadDishes(t)
	got := allergens.Label(dishes[5])
	if want := "Fruit salad: no listed allergens"; got != want {
		t.Errorf("Label = %q, want %q", got, want)
	}
}

func TestFindsTheDishesSafeForAnAllergy(t *testing.T) {
	got := allergens.SafeFor(loadDishes(t), "eggs")
	if want := []string{"Garden salad", "Cheese scone", "Fruit salad"}; !slices.Equal(got, want) {
		t.Errorf("SafeFor(eggs) = %v, want %v", got, want)
	}
}
