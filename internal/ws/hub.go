package ws

import (
	"collab-editor/internal/repository"
	"encoding/json"
	"log"
)

// Hub maintains the set of active clients and broadcasts messages to the
// clients.
type Hub struct {
	// Registered clients.
	clients map[*Client]bool

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
    
    // Sessions map: DocumentID -> *Session
    sessions map[string]*Session
    
    repo *repository.DocumentRepository
}

func NewHub(repo *repository.DocumentRepository) *Hub {
	return &Hub{
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
        sessions:   make(map[string]*Session),
        repo:       repo,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
                // If client was in a session, remove them
                if client.DocumentID != "" {
                    if session, exists := h.sessions[client.DocumentID]; exists {
                        session.unregister <- client
                        // Clean up session if empty?
                        // For now we keep it around or check count.
                        // Ideally session cleans itself up.
                    }
                }
				delete(h.clients, client)
				close(client.send)
			}
		}
	}
}

func (h *Hub) handleMessage(client *Client, message []byte) {
    // Basic parsing to interpret type
    var msg map[string]interface{}
    if err := json.Unmarshal(message, &msg); err != nil {
        log.Printf("Invalid JSON: %v", err)
        return
    }
    
    msgType, _ := msg["type"].(string)
    
    switch msgType {
    case "JOIN":
        docID, _ := msg["documentId"].(string)
        userID, _ := msg["userId"].(string)
        username, _ := msg["username"].(string)
        
        if docID == "" || userID == "" {
            return
        }
        
        // Find or create session
        session, exists := h.sessions[docID]
        if !exists {
            // Load from DB
            doc, err := h.repo.GetDocumentByID(docID)
            if err != nil || doc == nil {
                // Error or not found
                // We could send error back.
                return 
            }
            session = NewSession(docID, doc, h.repo)
            h.sessions[docID] = session
            go session.Run()
        }
        
        // Update client info
        client.DocumentID = docID
        client.UserID = userID
        client.Username = username
        
        // Register client to session
        session.register <- client
        
    case "OPERATION", "CURSOR", "LEAVE":
        // Forward to session
        if client.DocumentID != "" {
            if session, exists := h.sessions[client.DocumentID]; exists {
                session.broadcast <- &ClientMessage{Client: client, Message: message, Type: msgType}
            }
        }
    }
}

type ClientMessage struct {
    Client  *Client
    Message []byte
    Type    string
}
