//socket-server project main.go

package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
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
	Password string //this should probably be hashed in a later version
	Online bool
	Connection net.Conn
	Ch chan string
}

//postgres port 5432

// TODO:
// Goal for today
// allow you to log in with a username
// send a message to a specific user with their username
// if they're online it sends the message
// if theyre not online the server sends an error

// How will we send the information about what clients are online
// piggy back it on every message? kinda gross
func main() {
	// var userAddresses map[string]chan string
	// var userAddresses = make(map[string]chan string)
	// userAddresses := make(map[string]chan string)
	userAddresses := make(map[User]chan string)
	connectedUsers := 
	// each user has a list of messages
	// userMessages := make(map[User][]string)
	fmt.Println("Server running...")
	server, err := net.Listen(SERVER_TYPE, SERVER_HOST+":"+SERVER_PORT)
	if err != nil {
		fmt.Println("Error listening:", err.Error())
		os.Exit(1)
	}

	defer server.Close()
	fmt.Println("Listening on:" + SERVER_HOST + ":" + SERVER_PORT)
	fmt.Println("Waiting for client...")
	// var broadcastChannels []chan string
	// broadcastChannels = make([]chan string, 1)
	// var wg sync.WaitGroup
	for {
		connection, err := server.Accept()
		if err != nil {
			fmt.Println("Error accepting: ", err.Error())
			os.Exit(1)
		}
		buf := make([]byte, 1024)
		mLen, err := connection.Read(buf)
		if err != nil {
			panic(err.Error())
		}
		user := new(User)
		json.Unmarshal(buf[:mLen], &user)
		ch := make(chan string, 20)
		// var buffer = make([]byte, 1024)
		// mLen, err := connection.Read(buffer)
		// userAddresses[string(buffer[:mLen])+connection.RemoteAddr().Network()] = ch
		// userAddresses[connection.RemoteAddr().String()] = ch
		userAddresses[*user] = ch
		fmt.Println(connection.RemoteAddr())
		// buffer := make([]byte, 1024)
		// mLen, err := connection.Read(buffer)
		// if string(buffer[:mLen]) == "1" {
		// 	go processClient(connection)
		// } else if string(buffer[:mLen]) == "2" {

		// }
		fmt.Println("Client connected")
		go processClient(connection, &userAddresses, *user)
	}
}

func processClient(connection net.Conn, channels *map[User]chan string, user User) {
	//do not modify channels
	//this will work but I should probably make a router function that can handle the routing
	//as well as manage the map, which is effectively a routing table
	// buffer := make([]byte, 1024)
	// connected := true
	// for connected {
	// 	mLen, err := connection.Read(buffer)
	// 	if err != nil {
	// 		fmt.Println("Error reading:", err.Error())
	// 	}
	// 	fmt.Println("Recieved: ", string(buffer[:mLen]))
	// 	_, err = connection.Write([]byte("Thanks! Got your message: " + string(buffer[:mLen])))
	// }
	if net
	var wg sync.WaitGroup
	wg.Add(1)
	wg.Add(1)
	go receiveMessage(connection, channels, user)
	go sendMessage(connection, channels, user)
	wg.Wait()
	connection.Close()
}

func receiveMessage(connection net.Conn, channels *map[User]chan string, user User) {
	for {
		buff := make([]byte, 2048)
		mLen, err := connection.Read(buff)
		if err != nil {
			panic(err.Error())
		}
		for k, v := range *channels {
			if k != user {
				v <- "From: " + strings.TrimSpace(user.UserName) + "\n" + strings.TrimSpace(string(buff[:mLen])) + "\n" + time.Now().Local().String()
			}
		}
	}
}

func sendMessage(connection net.Conn, channels *map[User]chan string, user User) {
	for {
		ch := (*channels)[user]
		// ch := (*channels)[connection.RemoteAddr().String()]
		message := fmt.Sprintf("%q", <-ch)
		connection.Write([]byte(message))
	}
}

// func onlineClients(connection net.Conn, channels *map[User]chan string, user User, connected *bool) {
// 	if *connected {
// 		userList := make([]User, 2)
// 		for k := range *channels {
// 			if k != user {
// 				userList = append(userList, k)
// 			}
// 		}
// 		userListJson, err := json.Marshal(userList)
// 		if err != nil {
// 			panic(err.Error())
// 		}
// 		connection.Write(userListJson)
// 		time.Sleep(1 * time.Minute)
// 	}
// }

func onlineClients(connection net.Conn, connectedUsers *[]User) {

}

// func onlineClients(connection net.Conn, channels *map[User]chan string) {
// 	numberOfClients := string(len(*channels))
// 	connection.Write([]byte(numberOfClients))
// 	for k := range *channels {
// 		connection.Write([]byte(json.Marshal(k)))
// 	}
// }

// func saveMessage(key string, message string, userMessages *map[string][]string) {
// 	userMessageArray := (*userMessages)[key]
// 	(*userMessages)[key] = append(userMessageArray, message)
// }
