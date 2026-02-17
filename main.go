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
		log.Print(err.Error())
	}

	time.Sleep(10 * time.Second)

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

func listenConnections(listener net.Listener, jobs chan net.Conn) {
	for {
		log.Println("waiting for client ")
		connection, err := listener.Accept()

		if err != nil {
			log.Print("accept error : ", err)
		}

		// connection timout after 10 sec -> for both read/write req
		connection.SetReadDeadline(time.Now().Add(5 * time.Second))
		connection.SetWriteDeadline(time.Now().Add(5 * time.Second))

		if err != nil {
			log.Print(err)
		}

		log.Print("client received ! ")

		jobs <- connection

	}
}

func main() {

	listener, err := net.Listen("tcp", PORT)

	if err != nil {
		log.Println(err)
	}
	log.Print("Server chal raha hai 🚀")

	jobs := make(chan net.Conn, 100)

	for i := 0; i < WORKER_COUNT; i++ {
		go worker(i, jobs)
	}

	listenConnections(listener, jobs)

}
