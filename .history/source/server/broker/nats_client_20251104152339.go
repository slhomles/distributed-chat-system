package broker

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type BrokerClient struct {
	conn *nats.Conn
}

// ConnectNATS tạo kết nối đến NATS server
func ConnectNATS(url string) (*BrokerClient, error) {
	opts := []nats.Option{
		nats.Name("chat-server"),
		nats.Timeout(5 * time.Second),
		nats.ReconnectWait(2 * time.Second),
		nats.MaxReconnects(5),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("[NATS] Disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("[NATS] Reconnected to %s", nc.ConnectedUrl())
		}),
	}

	nc, err := nats.Connect(url, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect NATS: %w", err)
	}
	log.Printf("[NATS] Connected to %s", url)
	return &BrokerClient{conn: nc}, nil
}

func (b *BrokerClient) Close() {
	if b.conn != nil && !b.conn.IsClosed() {
		b.conn.Close()
		log.Println("[NATS] Connection closed")
	}
}

// Hàm tiện ích publish/subscribe
func (b *BrokerClient) PublishMessage(roomID string, message string) error {
	subj := fmt.Sprintf("chat.room.%s", roomID)
	return b.conn.Publish(subj, []byte(message))
}

func (b *BrokerClient) SubscribeRoom(roomID string, handler func(msg string)) error {
	subj := fmt.Sprintf("chat.room.%s", roomID)
	_, err := b.conn.Subscribe(subj, func(m *nats.Msg) {
		handler(string(m.Data))
	})
	return err
}
aaáấ
