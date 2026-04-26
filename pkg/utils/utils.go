package utils

import (
	"encoding/json"
	"net/http"
)

func ParseBody(req *http.Request, x interface{}) {
	json.NewDecoder(req.Body).Decode(x)
}
