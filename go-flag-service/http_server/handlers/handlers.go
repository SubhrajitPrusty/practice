package handlers

import (
	"encoding/json"
	"net/http"

	"goplay/api/structs"
)

var httpFlags = []structs.Flags{
	{Name: "verbose", Description: "Enable verbose logging", Value: "false"},
	{Name: "port", Description: "Port to run the server on", Value: "8080"},
	{Name: "timeout", Description: "Request timeout in seconds", Value: "30"},
}

// ListFlagsHandler lists all available flags
func ListFlagsHandler(w http.ResponseWriter, r *http.Request) {
	flagsAsJson, err := json.Marshal(&httpFlags)
	if err != nil {
		http.Error(w, "Failed to marshal flags", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(flagsAsJson)
}

// GetFlagHandler retrieves a specific flag by name
func GetFlagHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	for _, flag := range httpFlags {
		if flag.Name == name {
			flagAsJson, err := json.Marshal(&flag)

			if err != nil {
				http.Error(w, "Failed to marshal flag", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusOK)
			w.Write(flagAsJson)
			return

		}
	}
}
