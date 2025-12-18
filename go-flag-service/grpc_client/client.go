package main

import (
	"context"
	"encoding/json"
	"goplay/api/gen/proto"
	"goplay/api/gen/proto/protoconnect"
	"log"
	"net/http"
)

func main() {
	client := protoconnect.NewFlagServiceClient(
		http.DefaultClient,
		"http://localhost:5050",
	)

	res, err := client.ListFlags(
		context.Background(),
		&proto.ListFlagsRequest{},
	)

	if err != nil {
		log.Println(err)
		return
	}

	var flagJson []byte
	flagJson, err = json.Marshal(res.Flags)
	if err != nil {
		log.Println(err)
		return
	}

	log.Println("Flags:", string(flagJson))

}
