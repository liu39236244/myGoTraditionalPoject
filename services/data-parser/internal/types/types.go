package types

type ParseRequest struct {
    DataType string `json:"dataType"`
    Data     string `json:"data"`
}

type ParseResponse struct {
    Result string `json:"result"`
    Count  int    `json:"count"`
}
