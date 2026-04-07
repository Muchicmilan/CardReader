package services

import "sync"

type NotificationService struct {
	clients []chan bool
	mu      sync.Mutex
}

type NotificationServiceInterface interface {
	Register() chan bool
	Unregister(ch chan bool)
	Notify()
}

var _ NotificationServiceInterface = (*NotificationService)(nil)

func (ns *NotificationService) Register() chan bool {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	ch := make(chan bool, 1)
	ns.clients = append(ns.clients, ch)
	return ch
}

func (ns *NotificationService) Unregister(ch chan bool) {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	for i, client := range ns.clients {
		if client == ch {
			ns.clients = append(ns.clients[:i], ns.clients[i+1:]...)
			close(ch)
			break
		}
	}
}

func (ns *NotificationService) Notify() {
	ns.mu.Lock()
	defer ns.mu.Unlock()
	for _, client := range ns.clients {
		select {
		case client <- true:
		default:
		}
	}
}
