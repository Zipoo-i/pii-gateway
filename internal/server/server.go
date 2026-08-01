package server

import (
	"encoding/json"
	"log"
	"net/http"
)

type messageRequest struct {
	Text string `json:"text"`
}
	