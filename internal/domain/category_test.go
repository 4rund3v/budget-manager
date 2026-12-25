package domain

import (
	"fmt"
	"testing"
)

func TestGroupSpending(t *testing.T) {
	categories := []Category{{ID: 1, Name: "Food"}, {ID: 2, Name: "Bakery", ParentID: 1}, {ID: 3, Name: "Food outside", ParentID: 1}, {ID: 4, Name: "Rent"}}
	flat := []CategoryTotal{
		{CategoryID: 4, Name: "Rent", Amount: 500}, {CategoryID: 3, Name: "Food outside", Amount: 400}, {CategoryID: 1, Name: "Food", Amount: 50},
		{CategoryID: 2, Name: "Bakery", Amount: 100}, {Name: "Cashback", Amount: -20},
	}
	got := GroupSpending(flat, categories)
	want := "[{1 Food 550 [{3 Food outside 400 []} {2 Bakery 100 []} {1 Food, general 50 []}]} {4 Rent 500 []} {0 Cashback -20 []}]"
	if fmt.Sprint(got) != want {
		t.Errorf("got  %v\nwant %s", got, want)
	}

	changes := CompareSpending([][]CategoryTotal{GroupSpending(flat[3:4], categories), got})
	food := changes[0]
	if food.Previous != 100 || food.Average != 100 || len(food.Within) != 3 || food.Within[1].Name != "Bakery" || food.Within[1].Previous != 100 || food.Within[0].Average != 0 {
		t.Errorf("food = %+v", food)
	}
}
