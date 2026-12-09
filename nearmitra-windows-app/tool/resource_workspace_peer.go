// Explicit loopback-only protocol fixture for the isolated validation desktop.
// Outgoing discovery/sensor requests use real code at 127.0.0.2:43889.
// Stop the fixture before restoring the installed desktop.
// Never use this fixture to claim that Android owner approval was tested.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"sync/atomic"
	"time"
)

func main() {
	countPath := flag.String("count-file", "", "generated request count evidence")
	flag.Parse()
	log.SetOutput(os.Stderr)
	var count atomic.Int32
	writeCount := func() {
		if *countPath != "" {
			if err := os.WriteFile(*countPath, []byte(fmt.Sprint(count.Load())), 0600); err != nil {
				log.Fatal(err)
			}
		}
	}
	listener, err := net.Listen("tcp4", "127.0.0.2:43889")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	writeCount()
	go func() {
		conn, err := net.DialUDP("udp4", &net.UDPAddr{IP: net.ParseIP("127.0.0.2")}, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 43888})
		if err != nil {
			log.Print(err)
			return
		}
		defer conn.Close()
		payload := []byte(`{"type":"discover","sender_id":"resource-workspace-fixture-phone","sender":"Fixture phone (simulated approval)","id":"resource-workspace-fixture-phone","name":"Fixture phone (simulated approval)"}`)
		for {
			conn.Write(payload)
			time.Sleep(200 * time.Millisecond)
		}
	}()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(3 * time.Second))
			var request map[string]interface{}
			if json.NewDecoder(conn).Decode(&request) != nil {
				return
			}
			if request["type"] == "sensor_request" {
				count.Add(1)
				writeCount()
				json.NewEncoder(conn).Encode(map[string]interface{}{"type": "sensor_response", "sensors": map[string]interface{}{"battery": map[string]interface{}{"level": 73, "charging": true}, "gps": map[string]interface{}{"lat": 11.11, "lng": 22.22}, "private": "DO_NOT_EXPOSE"}})
			} else if request["type"] == "hello" {
				json.NewEncoder(conn).Encode(map[string]interface{}{"type": "hello", "sender_id": "resource-workspace-fixture-phone", "sender": "Fixture phone (simulated approval)"})
			}
		}()
	}
}
