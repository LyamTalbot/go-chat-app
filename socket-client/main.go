package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

const (
	SERVER_HOST = "localhost"
	SERVER_PORT = "9988"
	SERVER_TYPE = "tcp"
)

type User struct {
	UserName string
	Online   bool
}

type Message struct {
	Addressee   string
	Content     string
	MessageTime time.Time
}

func main() {
	//establish connection
	connection, err := net.Dial(SERVER_TYPE, SERVER_HOST+":"+SERVER_PORT)
	if err != nil {
		panic(err)
	}
	// connected = true
	//send some data
	reader := bufio.NewReader(os.Stdin)
	//send a username over the new connection
	fmt.Print("Enter username: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		panic(err.Error())
	}
	fmt.Print("Enter password: ")
	password, err := reader.ReadString('\n')
	if err != nil {
		panic(err.Error())
	}
	//send password as username
	userJson, err := json.Marshal("username: " + username + "password:" + password)
	if err != nil {
		panic(err.Error())
	}
	connection.Write(userJson)
	var wg sync.WaitGroup
	wg.Add(1)
	go sender(connection)
	wg.Add(1)
	go receiver(connection)
	wg.Wait()
	defer connection.Close()
}

// func onlineStatus(connection net.Conn) []string {
// 	connectedUsers := make([]string, 2)

// }

// the connection handler will handle everything related to the connection
// I'm doing this to try and shorten main
// as we drill down into lower level routines that do more specific jobs
// we can pass off more data to them
// so in the connection handler we can pull the friends list from the server
// we can then pass that to other functions that need it
// the connection handler can also call the go routine that handles the presence part of the app
// the initial call to which could populate our friends list for us
// sort of like [here are your friends and these ones are online]
func connnectionHandler(connection net.Conn, friendsList map[string]User)

func receiver(connection net.Conn) {
	for {
		buff := make([]byte, 2048)
		mLen, err := connection.Read(buff)
		if err != nil {
			panic(err.Error())
		}
		fmt.Println("Received: ", string(buff[:mLen]))
	}
}

func sender(connection net.Conn) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Enter message: ")
		message, err := reader.ReadString('\n')
		if err != nil {
			panic(err.Error())
		}
		connection.Write([]byte(message))
	}
}

// either periodically call this function
// or have it run indefinitely in a separate go routine until terminated
func onlinePresence(connection net.Conn) map[string]User {

}
