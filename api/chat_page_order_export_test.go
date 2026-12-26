package api

// ChatHooks gives the channels and the orders their chat hooks, as the
// server does when it starts sending (the page order card's Started).
func (s *Server) ChatHooks() { s.chatHooks() }
