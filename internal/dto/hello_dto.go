package dto

type HelloRequest struct {
	Name string `json:"name"`
}

type HelloResponse struct {
	Hello string `json:"hello"`
}
