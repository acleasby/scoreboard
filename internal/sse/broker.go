package sse

type Broker struct {
	subscribers map[string]map[chan []byte]struct{}
	broadcast   chan broadcastMsg
	subscribe   chan subscribeMsg
	unsubscribe chan unsubscribeMsg
}

type broadcastMsg struct {
	gameID string
	data   []byte
}

type subscribeMsg struct {
	gameID string
	ch     chan []byte
}

type unsubscribeMsg struct {
	gameID string
	ch     chan []byte
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[string]map[chan []byte]struct{}),
		broadcast:   make(chan broadcastMsg, 100),
		subscribe:   make(chan subscribeMsg, 100),
		unsubscribe: make(chan unsubscribeMsg, 100),
	}
}

func (b *Broker) Run() {
	for {
		select {
		case msg := <-b.subscribe:
			if b.subscribers[msg.gameID] == nil {
				b.subscribers[msg.gameID] = make(map[chan []byte]struct{})
			}
			b.subscribers[msg.gameID][msg.ch] = struct{}{}

		case msg := <-b.unsubscribe:
			if subs, ok := b.subscribers[msg.gameID]; ok {
				delete(subs, msg.ch)
				close(msg.ch)
				if len(subs) == 0 {
					delete(b.subscribers, msg.gameID)
				}
			}

		case msg := <-b.broadcast:
			if subs, ok := b.subscribers[msg.gameID]; ok {
				for ch := range subs {
					select {
					case ch <- msg.data:
					default:
						// Skip slow clients
					}
				}
			}
		}
	}
}

func (b *Broker) Subscribe(gameID string) chan []byte {
	ch := make(chan []byte, 10)
	b.subscribe <- subscribeMsg{gameID: gameID, ch: ch}
	return ch
}

func (b *Broker) Unsubscribe(gameID string, ch chan []byte) {
	b.unsubscribe <- unsubscribeMsg{gameID: gameID, ch: ch}
}

func (b *Broker) Broadcast(gameID string, data []byte) {
	b.broadcast <- broadcastMsg{gameID: gameID, data: data}
}
