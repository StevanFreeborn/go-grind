package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/StevanFreeborn/go-grind/internal/models/coffee"
	"github.com/StevanFreeborn/go-grind/internal/persistence/store"
)

type CoffeeHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	GetAll(w http.ResponseWriter, r *http.Request)
	Remove(w http.ResponseWriter, r *http.Request)
	Replace(w http.ResponseWriter, r *http.Request)
}

type coffeeHandler struct {
	coffeeStore store.Store[coffee.Coffee]
}

func NewCoffeeHandler(coffeeStore store.Store[coffee.Coffee]) CoffeeHandler {
	return &coffeeHandler{
		coffeeStore: coffeeStore,
	}
}

func (h *coffeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateCoffeeRequest

	jsonDecoder := json.NewDecoder(r.Body)
	decodingErr := jsonDecoder.Decode(&req)

	requestErrors, isValid := req.Validate()

	if isValid == false {
		SendProblemDetails(w, requestErrors, http.StatusBadRequest)
		return
	}

	if decodingErr != nil {
		http.Error(w, "Unable to decode JSON", http.StatusInternalServerError)
		return
	}

	coffee := coffee.From(req.Name)
	coffeeId := h.coffeeStore.Add(coffee)

	res := CreateCoffeeResponse{
		Id: coffeeId,
	}

	data, marshalError := json.Marshal(res)

	if marshalError != nil {
		http.Error(w, "Unable to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	w.Write(data)
}

func (h *coffeeHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, parseIdError := strconv.Atoi(r.PathValue("id"))

	if parseIdError != nil {
		http.Error(w, "Unable to get id", http.StatusBadRequest)
		return
	}

	coffee, getError := h.coffeeStore.Get(id)

	if getError != nil {
		http.Error(w, "Unable to get coffee", http.StatusInternalServerError)
		return
	}

	res := CoffeeResponse{
		Id:   id,
		Name: coffee.GetName(),
	}

	data, marshalError := json.Marshal(res)

	if marshalError != nil {
		http.Error(w, "Unable to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	w.Write(data)
}

// TODO: Support paging through this
func (h *coffeeHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	coffees := h.coffeeStore.GetAll()
	coffeeResponses := []CoffeeResponse{}

	for i, coffee := range coffees {
		coffeeResponse := CoffeeResponse{
			Id:   i,
			Name: coffee.GetName(),
		}

		coffeeResponses = append(coffeeResponses, coffeeResponse)
	}

	data, marshalError := json.Marshal(coffeeResponses)

	if marshalError != nil {
		http.Error(w, "Unable to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	w.Write(data)
}

func (h *coffeeHandler) Replace(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(w, "Unable to get id", http.StatusBadRequest)
		return
	}

	var req CreateCoffeeRequest

	jsonDecoder := json.NewDecoder(r.Body)
	decodingErr := jsonDecoder.Decode(&req)

	if decodingErr != nil {
		http.Error(w, "Unable to decode JSON", http.StatusInternalServerError)
		return
	}

	coffee := coffee.From(req.Name)
	replaceErr := h.coffeeStore.Replace(id, coffee)

	if replaceErr != nil {
		http.Error(w, "Unable to update coffee", http.StatusInternalServerError)
		return
	}

	res := CreateCoffeeResponse{
		Id: id,
	}

	data, marshalError := json.Marshal(res)

	if marshalError != nil {
		http.Error(w, "Unable to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	w.Write(data)
}

func (h *coffeeHandler) Remove(w http.ResponseWriter, r *http.Request) {
	id, parseIdErr := strconv.Atoi(r.PathValue("id"))

	if parseIdErr != nil {
		http.Error(w, "Unable to get id", http.StatusBadRequest)
		return
	}

	removeErr := h.coffeeStore.Remove(id)

	if removeErr != nil {
		http.Error(w, "Unable to remove coffee", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusNoContent)
}
