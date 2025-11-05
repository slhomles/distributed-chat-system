package broker

import (
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

var NatsConn *nats.Conn

func ConnectNATS() *nats.Conn {
	if NatsConn != nil {
		return NatsConn
	}
	natsURL := "nats://localhost:4222" // kết nối tới NATS cục bộ
	nc, err := nats.Connect(natsURL, nats.Name("ChatServer"), nats.Timeout(5*time.Second))
	if err != nil {
		log.Fatalf("[NATS] Kết nối thất bại: %v", err)
	}
	log.Println("[NATS] Đã kết nối tới:", natsURL)
	NatsConn = nc
	return nc
}
