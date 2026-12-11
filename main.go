package main

import (
"fmt" 
"log" 
"os"
"github.com/joho/godotenv"
"github.com/go-chi/chi"
"github.com/go-chi/cors"
)

func main() {
	godotenv.Load()

	portString := os.Getenv("PORT")

	if portString == "" {
		//log.Fatal : exit the program
		log.Fatal("PORT is not found in the environment")

	}
	router := chi.NewRouter()

	srv := &http.Server{
		Handler
	}

	fmt.Println("Port:", portString)
}