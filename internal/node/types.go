package node

type setRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type getResponse struct {
	Value string `json:"value"`
}

type statusResponse struct {
	Status string `json:"status"`
}