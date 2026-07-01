package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	baseURL := "http://localhost:80"
	email := "demo@unifiedvoice.com"
	password := "Demo1234!"
	agentID := "01KWCNRWV71X2A3C8385JNRDES"

	question := "What are the top 3 customers by total order amount?"
	if len(os.Args) > 1 {
		question = strings.Join(os.Args[1:], " ")
	}

	fmt.Println("=== E-Commerce Customer Support Agent Test ===")
	fmt.Println()

	token := login(baseURL, email, password)
	fmt.Println("Got JWT token")

	wsURL := fmt.Sprintf("ws://localhost:80/v1/agents/%s/connect?token=%s", agentID, token)
	fmt.Println("Connecting to agent...")

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		fmt.Printf("ERROR: WebSocket dial failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Read session_started
	_, msg, _ := conn.ReadMessage()
	var started map[string]interface{}
	json.Unmarshal(msg, &started)
	fmt.Printf("Session started: %s (agent: %s)\n", started["session_id"], started["agent_name"])
	fmt.Println()

	// Send text input
	fmt.Printf("Question: %s\n", question)
	fmt.Println()
	textMsg := map[string]string{"type": "text_input", "text": question}
	conn.WriteJSON(textMsg)

	// Collect responses with timeout
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	var fullResponse strings.Builder
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var envelope map[string]interface{}
		json.Unmarshal(msg, &envelope)
		msgType, _ := envelope["type"].(string)

		switch msgType {
		case "transcript_final":
			fmt.Printf("[STT] %s\n", envelope["text"])
		case "tts_start":
			fmt.Println("[TTS Start]")
		case "llm_token":
			token, _ := envelope["token"].(string)
			fullResponse.WriteString(token)
			fmt.Print(token)
		case "tool_call_start":
			fmt.Printf("\n[Tool Call] %s(%v)\n", envelope["tool_name"], envelope["arguments"])
		case "tool_call_end":
			result, _ := envelope["result"].(string)
			if len(result) > 200 {
				result = result[:200] + "..."
			}
			fmt.Printf("[Tool Result] %s\n", result)
		case "tts_end":
			fmt.Println("\n[TTS End]")
			goto done
		case "trace":
			// skip trace events for readability
		case "error":
			fmt.Printf("\n[ERROR] %s: %s\n", envelope["code"], envelope["message"])
			goto done
		default:
			fmt.Printf("[%s] %s\n", msgType, string(msg))
		}
	}

done:
	fmt.Println()
	fmt.Println("=== Full Response ===")
	fmt.Println(fullResponse.String())
	fmt.Println()

	// End session
	conn.WriteJSON(map[string]string{"type": "end_session"})
	fmt.Println("Session ended")
}

func login(baseURL, email, password string) string {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := http.Post(baseURL+"/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("ERROR: Login failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(data, &result)
	dataMap := result["data"].(map[string]interface{})
	return dataMap["access_token"].(string)
}
