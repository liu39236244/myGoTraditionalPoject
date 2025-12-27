package types

type ReceiveRequest struct {
    Source string `json:"source"`
    Data   string `json:"data"`
}

type ReceiveResponse struct {
    Message string `json:"message"`
    ID      string `json:"id"`
}
