package main

import (
	"fmt"

	"Groupie-Tracker/api"
)

func main() {
	artists, err := api.GetArtists()
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println("Nombre d'artistes :", len(artists))
	fmt.Println("Premier artiste :", artists[0].Name)
}
