package main

import(
	"fmt"
	"log"
	"encoding/json"
	"net/http"
	"math/rand"
	"strconv"
	"github.com/gorilla/mux"
)

type Movie struct{
	ID string `json:"id"`
	Isbn string `json:"isbn"`
	Title string `json:"title"`
	Director *Director `json:"director"`
}

type Director struct{
	Firstname string `json:"firstname"`
	Lastname string `json:"lastname"`
}

var movies []Movie

func getMovies(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

func deleteMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	for index, item := range movies{
		if(item.ID == params["id"]){
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}

	json.NewEncoder(w).Encode(movies) //returns movies after delteing the movie
}

func getMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for _, item := range movies{
		if(item.ID == params["id"]){
			json.NewEncoder(w).Encode(item) //returns the movie details by looking into id
			return
		}
	}
}

func createMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
	movie.ID = strconv.Itoa(rand.Intn(100000)) //first generate random number from 1 to 10000 then converts it to string
	movies = append(movies, movie)

	json.NewEncoder(w).Encode(movies) //prints all the movies after adding a new movie 
}

func updateMovie(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	
}

func main(){
	r := mux.NewRouter()

	r.HandleFunc("/movies", getMovies).Methods("GET") //all movies
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET") //movie by id
	r.HandleFunc("/movies", createMovie).Methods("POST") //create a new movie
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT") //update movie by a id
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE") //Delete a movie by id

	fmt.Println("Starting server at port 8000")
	log.Fatal(http.ListenAndServe(":8000", r))
}