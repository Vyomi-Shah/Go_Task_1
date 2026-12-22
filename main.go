package main //execution yaha se start hoga of the full code.

import (
	"context" // basically a timer, i.e ek time limit maintain krta hai for exec of function
	"log"     // error print krne ke liye use hota hai
	"os"      //operating sys, used for reading environment varibales here
	"time"    //used to set time limit for db operations

	"github.com/gin-gonic/gin"     //this is the web framework, it creates our http server
	"github.com/joho/godotenv"     //loads .env files and reads configuration
	"realm1-task-api/database"     // connects to mongoDB
	"realm1-task-api/handlers"     //handles requets
	"realm1-task-api/monitoring"   //tracks usage
	"realm1-task-api/repositories" // used for database operations
	"realm1-task-api/routes"       //registers url
	"realm1-task-api/services"     //business logic
)

func main() {
	godotenv.Load() // this function loads the variables from my env file

	mongoURI := os.Getenv("MONGO_URI") // this function is used to fetch the url value from thr .env file instead of hardcoding it
	if mongoURI == "" {                // by doing this if the add of the database is changes, we can directly chnage it in the
		log.Fatal("MONGO_URI is missing") // env file, and the code will stil run perfectly.
	}

	databaseName := os.Getenv("MONGO_DATABASE")
	if databaseName == "" {
		databaseName = "realm1_tasks"
	}

	client, err := database.ConnectDB(mongoURI) //connect to mongodb using the url we recieved
	if err != nil {                             //this says that if there is an error, stop the execution of the code
		log.Fatal(err)
	}
	defer database.DisconnectDB(client) // this disconnects the mongodb db when main function is exec completely

	db := client.Database(databaseName) // selects the db we want to work wit from mongodb
	database.TaskCollection = db.Collection("tasks")
	database.UserCollection = db.Collection("users")
	database.RefreshTokenCollection = db.Collection("refresh_tokens")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) //imp line
	err = database.SetupIndexes(ctx)
	cancel()
	if err != nil {
		log.Fatal(err)
	}

	taskRepository := repositories.NewTaskRepository(database.TaskCollection)
	taskService := services.NewTaskService(taskRepository)
	taskHandler := handlers.NewTaskHandler(taskService)

	router := gin.Default()
	metrics := monitoring.NewMetrics()
	router.Use(metrics.Middleware())
	monitoring.RegisterRoutes(router, metrics)
	routes.AuthRoutes(router)
	routes.TaskRoutes(router, taskHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
