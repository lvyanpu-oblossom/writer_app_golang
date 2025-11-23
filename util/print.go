package util

import (
	"encoding/json"
	"fmt"
)

func JsonString(obj interface{}) string {
	b, err := json.Marshal(obj)
	if err != nil {
		return ""
	}
	return string(b)
}

func PrintJson(obj interface{}) {
	fmt.Println(JsonString(obj))
}
