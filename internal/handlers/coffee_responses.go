package handlers

type CreateCoffeeResponse struct {
	Id int `json:"id"`
}

type CoffeeResponse struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}
