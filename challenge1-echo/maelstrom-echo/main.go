/*
Receiving an echo message with fornat:
	src : c1
	dst : n1
	body: {
		type: echo,
		msg_id: 1,
		echo: "Some message"
	}


Sends back a message with format:

	src : c1
	dst : n1
	body: {
		type: echo_ok,
		msg_id: 1,
		in_reply_to: 1,
		echo: "Some message"
	}

*/

package main

import (
	"encoding/json"
	"log"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

func main() {

	// Initialized a new node n
	n := maelstrom.NewNode()

	// Tells the node when it recieves a message of type "echo"
	// should call the anonymous func
	n.Handle("echo", func(msg maelstrom.Message) error {

		// Transform message body to an unordered map
		// type -> string, msg_id -> number, echo -> some message
		var body map[string]any
		if err := json.Unmarshal(msg.Body, &body); err!= nil
		{
			return err
		}

		// Changes type in our map to "echo_ok"
		body["type"] = "echo_ok"

		// Return the msg bacj with updates type and adds 
		// the in_response_to field which holds the id of the 
		//msg it reponded to
		return n.Reply(msg,body)
	})

	if err := n.Run(); err != nill {
		log.Fatal(err)
	}
}