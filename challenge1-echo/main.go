package main

import (
	"encoding/json"
	"log"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

type server struct {
	node *maelstrom.Node
}

func (s *server) handlePing(msg maelstrom.Message) error {
	var body map[string]any
	err := json.Unmarshal(msg.Body, &body)
	if err != nil {
		return err
	}

	body["type"] = "pong"
	return s.node.Reply(msg, body)
}

func main() {
	srv := &server{
		node: maelstrom.NewNode(),
	}

	srv.node.Handle("ping", srv.handlePing)

	err := srv.node.Run()
	if err != nil {
		log.Fatal(err)
	}
}