package main

import (
	"log"
	"net"
	"time"
)

const (
	PORT         = ":8080"
	WORKER_COUNT = 5
)

func handleTcpConnection(connection net.Conn) {

	defer connection.Close()

	buff := make([]byte, 1000)

	_, err := connection.Read(buff)
	if err != nil {
		log.Fatal(err.Error())
	}

	time.Sleep(5 * time.Second)

	response := []byte(
		"HTTP/1.1 200 OK\r\n" +
			"Content-Type: text/plain\r\n" +
			"Content-Length: 15\r\n" +
			"\r\n" +
			"working...🔥\n",
	)
	connection.Write(response)

	log.Println("msg sent successfully 🚀")
}

func worker(id int, jobs <-chan net.Conn) {

	log.Printf("Worker %d piked up the task", id)

	for conn := range jobs {
		log.Printf("Worker %d handled the connection", id)
		handleTcpConnection(conn)
	}
}

func main() {

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalln(err)
	}
	log.Print("Server chal raha hai 🚀")

	jobs := make(chan net.Conn, 100)

	for i := 0; i < WORKER_COUNT; i++ {
		go worker(i, jobs)
	}

	for {
		log.Println("waiting for client ")
		connection, err := listener.Accept()

		if err != nil {
			log.Fatal(err)
		}

		log.Print("client received ! ")

		jobs <- connection

	}

}
