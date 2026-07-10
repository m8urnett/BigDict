package words

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestSortDeterministic(t *testing.T) {
	input := []string{"Banana", "apple", "cherry", "Apple", "banana"}
	want := Sort(input)

	for i := 0; i < 20; i++ {
		shuffled := append([]string{}, input...)
		rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

		got := Sort(shuffled)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Sort not deterministic across shuffles: got %v, want %v", got, want)
		}
	}
}

func TestSortCaseInsensitiveOrder(t *testing.T) {
	got := Sort([]string{"banana", "Apple", "cherry"})
	want := []string{"Apple", "banana", "cherry"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Sort() = %v, want %v", got, want)
	}
}
