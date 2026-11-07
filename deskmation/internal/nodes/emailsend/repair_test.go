package emailsend

import (
	"context"
	"deskmation/internal/model"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestSMTPStopsOnCancellation(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	portNumber, _ := strconv.Atoi(port)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := (&EmailSendNode{}).Execute(ctx, nil, &model.Node{Parameters: map[string]interface{}{"host": "127.0.0.1", "port": portNumber, "from": "sender@example.test", "to": "receiver@example.test"}}, nil)
		done <- err
	}()
	connection, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled SMTP must report an error")
		}
	case <-time.After(300 * time.Millisecond):
		connection.Close()
		<-done
		t.Fatal("SMTP did not stop on cancellation")
	}
}
