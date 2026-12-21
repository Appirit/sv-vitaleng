package api

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"vitaleng/internal/domain"
	"vitaleng/internal/orchestrator"
)

// waitingCards : lecture bloquée jusqu'à l'annulation, comme la fenêtre du code porteur
type waitingCards struct {
	orchestrator.CardReader
	started chan struct{}
}

func (c waitingCards) ReadCPS(ctx context.Context) ([]domain.Practitioner, error) {
	close(c.started)
	<-ctx.Done()
	return nil, ctx.Err()
}

// L'arrêt annule la lecture en attente, la laisse répondre, puis Serve renvoie nil
func TestQuit(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cards := waitingCards{started: make(chan struct{})}
	s := NewServer(orchestrator.New(orchestrator.Deps{Cards: cards}), nil, nil)
	served := make(chan error, 1)
	go func() { served <- s.Serve(ln) }()

	client := &http.Client{Timeout: 10 * time.Second}
	post := func(path string) int {
		resp, err := client.Post("http://"+ln.Addr().String()+path, "", nil)
		if err != nil {
			t.Errorf("%s : %v", path, err)
			return 0
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	read := make(chan int, 1)
	go func() { read <- post("/api/cps/read") }()
	select {
	case <-cards.started:
	case <-time.After(10 * time.Second):
		t.Fatal("lecture non démarrée")
	}

	if code := post("/api/quit"); code != http.StatusNoContent {
		t.Errorf("quit : %d", code)
	}
	if code := <-read; code != http.StatusInternalServerError {
		t.Errorf("lecture annulée : %d", code)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("le serveur ne s'arrête pas")
	}
}

// Un autre site ouvert dans le navigateur, ou un simple lien (GET), ne peut pas arrêter le serveur
func TestQuitRefused(t *testing.T) {
	for _, method := range []string{"POST", "GET"} {
		s := NewServer(orchestrator.New(orchestrator.Deps{}), nil, nil)
		r := httptest.NewRequest(method, "/api/quit", nil)
		r.Host = "127.0.0.1:14400"
		r.Header.Set("Origin", "https://exemple.fr")
		w := httptest.NewRecorder()
		s.routes().ServeHTTP(w, r)
		if w.Code < 400 || s.ctx.Err() != nil {
			t.Errorf("%s : %d, arrêt %v", method, w.Code, s.ctx.Err())
		}
	}
}
