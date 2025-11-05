package broker

import (
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

var NatsConn *nats.Conn

// ConnectNATS khởi tạo kết nối đến NATS server
func ConnectNATS() *nats.Conn {
	if NatsConn != nil {
		return NatsConn
	}

	natsURL := "nats://localhost:4222"
	nc, err := nats.Connect(natsURL, nats.Name("ChatServer"), nats.Timeout(5*time.Second))
	if err != nil {
		log.Fatalf("[NATS] ❌ Kết nối thất bại: %v", err)
	}

	log.Println("[NATS] ✅ Đã kết nối tới:", natsURL)
	NatsConn = nc
	return nc
}

// PublishMessage gửi tin nhắn đến 1 topic (room)
func PublishMessage(roomID string, message string) error {
	if NatsConn == nil {
		ConnectNATS()
	}
	topic := "chat." + roomID
	return NatsConn.Publish(topic, []byte(message))
}

// SubscribeRoom đăng ký nhận tin nhắn trong 1 room
func SubscribeRoom(roomID string, callback func(string)) error {
	if NatsConn == nil {
		ConnectNATS()
	}
	topic := "chat." + roomID
	_, err := NatsConn.Subscribe(topic, func(msg *nats.Msg) {
		callback(string(msg.Data))
	})
	if err != nil {
		return err
	}
	log.Printf("[NATS] ✅ Subscribed room: %s", topic)
	return nil
}
