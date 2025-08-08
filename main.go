package main
import (
	"fmt"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

type Task struct{
	ID int `json:"id"`
	Name string `json:"name"`
}

var tasks []Task

func main(){
	r:=mux.NewRouter()
	r.HandleFunc("/tasks",getTasks).Methods("GET")
	r.HandleFunc("/tasks",createTask).Methods("POST")
	fmt.Println("Server running on Port 8000")
	http.ListenAndServe(":8000",r)
}

func getTasks(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)

}

func createTask( w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type","application/json")
	var task Task
	json.NewDecoder(r.Body).Decode(&task)
	tasks = append(tasks,task)
	json.NewEncoder(w).Encode(task)
}