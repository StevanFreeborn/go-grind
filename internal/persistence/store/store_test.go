package store_test

import (
	"slices"
	"testing"

	"github.com/StevanFreeborn/go-grind/internal/persistence/store"
)

func TestNewMemoryStore(t *testing.T) {
	t.Run("it should return non-nil value", func(t *testing.T) {
		intStore := store.NewMemoryStore[int]()

		if intStore == nil {
			t.Error("expected a non-nil value")
		}
	})
}

func TestAdd(t *testing.T) {
	t.Run("it should return one after initial add", func(t *testing.T) {
		expected := 1

		stringStore := store.NewMemoryStore[string]()
		result := stringStore.Add("hello")

		if result != expected {
			t.Errorf("expected an id of %d, but got an id of %d", expected, result)
		}
	})

	t.Run("it should return incrementing ids on successive adds", func(t *testing.T) {
		numOfAdds := 3

		stringStore := store.NewMemoryStore[string]()

		for num := range numOfAdds {
			expected := num + 1
			result := stringStore.Add("hello")

			if result != expected {
				t.Errorf("expected an id of %d, but got an id of %d", expected, result)
			}
		}
	})
}

func TestGet(t *testing.T) {
	t.Run("it should return previously added item", func(t *testing.T) {
		expected := "hello"

		stringStore := store.NewMemoryStore[string]()
		itemId := stringStore.Add(expected)
		result, err := stringStore.Get(itemId)

		if err != nil {
			t.Errorf("expected no error, but got an error: %s", err.Error())
		}

		if result != expected {
			t.Errorf("expected item to be %s, but got %s", expected, result)
		}
	})

	t.Run("it should return error when item is not found", func(t *testing.T) {
		expected := ""

		stringStore := store.NewMemoryStore[string]()
		result, err := stringStore.Get(1)

		if err == nil {
			t.Error("expected error, but got no error")
		}

		if result != expected {
			t.Errorf("expected item to be empty string, but got %s", result)
		}
	})
}

func TestReplace(t *testing.T) {
	t.Run("it should return no error if replacement succeeds", func(t *testing.T) {
		initialValue := "hello"
		expected := "world"

		stringStore := store.NewMemoryStore[string]()
		itemId := stringStore.Add(initialValue)

		err := stringStore.Replace(itemId, expected)
		result, _ := stringStore.Get(itemId)

		if err != nil {
			t.Errorf("expected no error, but got an error: %s", err.Error())
		}

		if result != expected {
			t.Errorf("expected %s, but got %s", expected, result)
		}
	})

	t.Run("it should return an error if replacement fails", func(t *testing.T) {
		stringStore := store.NewMemoryStore[string]()
		stringStore.Add("hello")

		err := stringStore.Replace(-1, "world")

		if err == nil {
			t.Error("expected error, but got no error")
		}
	})
}

func TestRemove(t *testing.T) {
	t.Run("it should return an error if unable to remove item", func(t *testing.T) {
		stringStore := store.NewMemoryStore[string]()
		stringStore.Add("hello")

		err := stringStore.Remove(-1)

		if err == nil {
			t.Error("expected error, but got no error")
		}
	})

	t.Run("it should not return an error if able to remove item", func(t *testing.T) {
		stringStore := store.NewMemoryStore[string]()
		itemId := stringStore.Add("hello")

		err := stringStore.Remove(itemId)

		if err != nil {
			t.Errorf("expected no error, but received error: %s", err.Error())
		}
	})
}

func TestGetAll(t *testing.T) {
	t.Run("it should return all items in the store", func(t *testing.T) {
		expectedItems := []string{
			"hello",
			"world",
		}

		stringStore := store.NewMemoryStore[string]()

		for _, item := range expectedItems {
			stringStore.Add(item)
		}

		result := stringStore.GetAll()

		slices.Sort(expectedItems)
		slices.Sort(result)

		if slices.Equal(expectedItems, result) == false {
			t.Errorf("got %s but wanted %s", result, expectedItems)
		}
	})
}
