package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/StevanFreeborn/go-grind/internal/handlers"
	"github.com/StevanFreeborn/go-grind/internal/models/coffee"
	"github.com/StevanFreeborn/go-grind/internal/persistence/store"
)

// TODO: Create helper method
// for sending requests with JSON

func TestCreate(t *testing.T) {
	t.Run("it should return 400 status when the name of the coffee is not given", func(t *testing.T) {
		store := store.NewMemoryStore[coffee.Coffee]()
		handler := handlers.NewCoffeeHandler(store)

		reqBody := map[string]any{
			"name": "",
		}

		jsonBytes, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/coffees", bytes.NewBuffer(jsonBytes))
		res := httptest.NewRecorder()

		handler.Create(res, req)

		expectedStatusCode := http.StatusBadRequest

		if res.Code != expectedStatusCode {
			t.Errorf("expected status code %d but got status code %d", expectedStatusCode, res.Code)
		}
	})

	t.Run("it should return 200 status when successful", func(t *testing.T) {
		store := store.NewMemoryStore[coffee.Coffee]()
		handler := handlers.NewCoffeeHandler(store)

		reqBody := map[string]any{
			"name": "dark roast coffee",
		}

		jsonBytes, _ := json.Marshal(reqBody)

		req := httptest.NewRequest(http.MethodPost, "/coffees", bytes.NewBuffer(jsonBytes))
		res := httptest.NewRecorder()

		handler.Create(res, req)

		if res.Code != http.StatusOK {
			t.Errorf("expected status code %d but got status code %d", http.StatusOK, res.Code)
		}

		var resBody map[string]any

		jsonDecoder := json.NewDecoder(res.Body)
		jsonDecoder.Decode(&resBody)

		id, idPresent := resBody["id"]
		idAsInt, idCastSuccessful := id.(float64)

		fmt.Println(id)

		if idPresent == false || idCastSuccessful == false || idAsInt <= 0 {
			t.Errorf("expected id greater than 0 but got %f", idAsInt)
		}
	})

}
