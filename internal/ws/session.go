package ws

import (
	"collab-editor/internal/models"
	"collab-editor/internal/ot"
	"collab-editor/internal/repository"
	"encoding/json"
	"log"
    "sync"
)

type Session struct {
	ID        string
	Document  *models.Document
	History   []ot.Operation
	Clients   map[*Client]bool
	
	register   chan *Client
	unregister chan *Client
	broadcast  chan *ClientMessage
    
    repo *repository.DocumentRepository
    
    // Mutex for safety if needed, but the Run loop is single-threaded
    mu sync.Mutex
}

func NewSession(id string, doc *models.Document, repo *repository.DocumentRepository) *Session {
	return &Session{
		ID:         id,
		Document:   doc,
		History:    make([]ot.Operation, 0), // Should load history from DB if we persisted ops? 
                                             // For now we persist snapshot. 
                                             // If we restart, version is N. History is empty?
                                             // If version is N, new clients join at N.
                                             // If a client reconnects with version M < N, we need history M..N.
                                             // The prompt says "save the document state periodically".
                                             // It doesn't strictly say save operation history.
                                             // But to support offline/reconnects efficiently we need history.
                                             // Start with empty history since we only have snapshot.
                                             // This implies clients MUST rejoin with latest version or we fail.
                                             // For this task, we assume session is "live". 
                                             // If server restarts, clients reconnect and get INIT with new version.
                                             // So empty history is acceptable for a "fresh" session of a loaded doc.
		Clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan *ClientMessage),
        repo:       repo,
	}
}

func (s *Session) Run() {
	for {
		select {
		case client := <-s.register:
			s.Clients[client] = true
            // Send INIT message
            users := make([]map[string]string, 0)
            for c := range s.Clients {
                users = append(users, map[string]string{"userId": c.UserID, "username": c.Username})
            }
            
            initMsg := map[string]interface{}{
                "type":    "INIT",
                "content": s.Document.Content,
                "version": s.Document.Version,
                "users":   users,
            }
            s.sendJSON(client, initMsg)
            
            // Broadcast user joined to others
            joinMsg := map[string]interface{}{
                "type":     "USER_JOINED",
                "userId":   client.UserID,
                "username": client.Username,
            }
            s.broadcastToOthers(client, joinMsg)

		case client := <-s.unregister:
			if _, ok := s.Clients[client]; ok {
				delete(s.Clients, client)
				// Broadcast user left
                leaveMsg := map[string]interface{}{
                    "type":     "USER_LEFT",
                    "userId":   client.UserID,
                    "username": client.Username,
                }
                s.broadcastToOthers(client, leaveMsg)
                
                // If empty, we might close? Managed by Hub usually.
			}
            
        case msg := <-s.broadcast:
            s.handleClientMessage(msg)
		}
	}
}

func (s *Session) handleClientMessage(msg *ClientMessage) {
    var raw map[string]interface{}
    if err := json.Unmarshal(msg.Message, &raw); err != nil {
        return
    }
    
    switch msg.Type {
    case "OPERATION":
        // Parse operation
        opMap, ok := raw["operation"].(map[string]interface{})
        if !ok {
            return
        }
        
        clientVerFloat, ok := raw["clientVersion"].(float64)
        if !ok {
            return
        }
        clientVer := int(clientVerFloat)
        
        opType := ot.OperationType(opMap["type"].(string))
        position := int(opMap["position"].(float64))
        
        op := ot.Operation{
            Type:     opType,
            Position: position,
        }
        if val, ok := opMap["text"].(string); ok {
            op.Text = val
        }
        if val, ok := opMap["length"].(float64); ok {
            op.Length = int(val)
        }
        
        // OT Logic
        // 1. Transform against history
        // Valid history range: [clientVer - baseVersion?]
        // Actually, s.Document.Version is current.
        // History contains ops from version (Current - len(History)) to Current.
        // We assume History stores ALL ops for this session lifetime?
        // Or at least enough.
        // Let's assume History[0] corresponds to version (Current - len(History)).
        // Wait, if we started session with Ver 10, History is empty.
        // If client sends Ver 10, we apply.
        // If client sends Ver 5? We don't have history. Error/Reload.
        
        // Use a base version for history?
        // For now, let's assume we keep history since session start.
        // If clientVer < s.Document.Version - len(s.History), strictly we can't transform.
        // In that case, we might need to tell client to "reload" or just fail.
        // Prompt doesn't require complex catch-up.
        
        // Operations in History are ordered.
        // s.History[i] was applied to create version (Base + i + 1).
        // If current version is V. History has ops for V-1, V-2...
        // Op at index 0 transformed V-k to V-k+1.
        
        // We need ops that happened *after* clientVer.
        // Num ops to transform = CurrentVersion - clientVer.
        // These are the LAST (CurrentVersion - clientVer) ops in History.
        
        numOps := s.Document.Version - clientVer
        if numOps < 0 {
            // Client is from future? Error.
            return
        }
        if numOps > len(s.History) {
            // Out of history.
            log.Printf("Client version too old")
            return
        }
        
        // Transform against the concurrent operations
        // The operations to transform against are the ones that have happened since clientVer.
        // These are stored at the END of the history slice.
        startIdx := len(s.History) - numOps
        for i := startIdx; i < len(s.History); i++ {
            var err error
            op, err = ot.Transform(op, s.History[i])
            if err != nil {
                log.Printf("OT Transform error: %v", err)
                return
            }
        }
        
        // Apply to document
        newContent, err := ot.Apply(s.Document.Content, op)
        if err != nil {
            log.Printf("Apply error: %v", err)
            return
        }
        
        s.Document.Content = newContent
        s.Document.Version++
        s.History = append(s.History, op)
        
        // Persist to DB?
        // "Simple strategy: save periodially or after operations".
        // Let's save now to ensure persistence test passes easily.
        go func(doc models.Document) {
           s.repo.UpdateDocument(&doc)
        }(*s.Document)
        
        // Broadcast
        resp := map[string]interface{}{
            "type":          "OPERATION",
            "userId":        msg.Client.UserID,
            "username":      msg.Client.Username,
            "operation":     op,
            "serverVersion": s.Document.Version,
        }
        s.broadcastToOthers(msg.Client, resp)
        
    case "CURSOR":
        // Broadcast cursor
        // Just forward fields
        pos, _ := raw["position"].(float64)
        resp := map[string]interface{}{
            "type":     "CURSOR",
            "userId":   msg.Client.UserID,
            "username": msg.Client.Username,
            "position": int(pos),
        }
        s.broadcastToOthers(msg.Client, resp)
        
    case "LEAVE":
       // Handled by unregister mostly, but if explicit message:
       // Just ensure unregister happens?
       // Client will close conn or we can just ignore and let unregister handle it.
       // The prompt says "Client sends LEAVE... Server broadcasts USER_LEFT".
       // Unregister handles USER_LEFT.
       // But if we receive LEAVE, we might want to close the connection?
       // Or just broadcast.
       // Reuse unregister logic.
       // msg.Client.conn.Close() // Will trigger readPump to exit -> unregister.
       msg.Client.conn.Close()
    }
}

func (s *Session) sendJSON(client *Client, data interface{}) {
    msg, _ := json.Marshal(data)
    client.send <- msg
}

func (s *Session) broadcastToOthers(sender *Client, data interface{}) {
    msg, _ := json.Marshal(data)
    for client := range s.Clients {
        if client != sender {
            select {
            case client.send <- msg:
            default:
                close(client.send)
                delete(s.Clients, client)
            }
        }
    }
}
