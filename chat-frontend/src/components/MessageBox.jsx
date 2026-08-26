import { useEffect, useRef, useState } from "react";
import axios from "axios";

const API = "http://localhost:8080";
const WS_URL = "ws://localhost:8080/ws";

export default function MessageBox({ user, activeUser }) {
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState("");
  const [ws, setWs] = useState(null);
  const bottomRef = useRef(null);

  // Fetch history dan setup WebSocket saat activeUser berubah
  useEffect(() => {
    if (!activeUser) return;

    fetchHistory();
    const socket = connectWebSocket();

    return () => {
      socket.close();
    };
  }, [activeUser]);

  // Auto scroll ke pesan terbaru
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const fetchHistory = async () => {
    try {
      const res = await axios.get(`${API}/messages?with=${activeUser.id}`, {
        headers: { Authorization: user.token },
      });
      setMessages(res.data || []);
    } catch (err) {
      console.error("Failed to fetch history:", err);
    }
  };

  const connectWebSocket = () => {
    const socket = new WebSocket(`${WS_URL}?token=${user.token}`);

    socket.onopen = () => {
      console.log("WebSocket connected");
    };

    socket.onmessage = (event) => {
      const msg = JSON.parse(event.data);

      // Hanya tampilkan pesan yang relevan dengan percakapan aktif
      const isRelevant =
        (msg.sender_id === user.userID && msg.receiver_id === activeUser.id) ||
        (msg.sender_id === activeUser.id && msg.receiver_id === user.userID);

      if (isRelevant) {
        setMessages((prev) => [
          ...prev,
          {
            id: Date.now(),
            sender_id: msg.sender_id,
            receiver_id: msg.receiver_id,
            content: msg.content,
            created_at: new Date().toISOString(),
          },
        ]);
      }
    };

    socket.onclose = () => {
      console.log("WebSocket disconnected");
    };

    socket.onerror = (err) => {
      console.error("WebSocket error:", err);
    };

    setWs(socket);
    return socket;
  };

  const sendMessage = () => {
    if (!input.trim() || !ws || ws.readyState !== WebSocket.OPEN) return;

    const msg = {
      type: "message",
      sender_id: user.userID,
      receiver_id: activeUser.id,
      content: input.trim(),
      username: user.username,
    };

    ws.send(JSON.stringify(msg));
    setInput("");
  };

  const handleKeyDown = (e) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  };

  const formatTime = (dateStr) => {
    const date = new Date(dateStr);
    return date.toLocaleTimeString("id-ID", {
      hour: "2-digit",
      minute: "2-digit",
    });
  };

  return (
    <>
      {/* Chat Header */}
      <div className="chat-header">
        <div
          className="user-avatar"
          style={{ width: 36, height: 36, fontSize: 14 }}
        >
          {activeUser.username.charAt(0).toUpperCase()}
        </div>
        <h3>{activeUser.username}</h3>
      </div>

      {/* Messages */}
      <div className="messages-container">
        {messages.length === 0 ? (
          <div
            style={{
              textAlign: "center",
              color: "#4b5563",
              marginTop: "40px",
              fontSize: "14px",
            }}
          >
            Belum ada pesan. Mulai percakapan! 👋
          </div>
        ) : (
          messages.map((msg) => {
            const isSent = msg.sender_id === user.userID;
            return (
              <div
                key={msg.id}
                className={`message-wrapper ${isSent ? "sent" : "received"}`}
              >
                <div className="message-bubble">{msg.content}</div>
                <span className="message-time">
                  {formatTime(msg.created_at)}
                </span>
              </div>
            );
          })
        )}
        <div ref={bottomRef} />
      </div>

      {/* Input Area */}
      <div className="message-input-area">
        <input
          type="text"
          placeholder={`Pesan ke @${activeUser.username}...`}
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
        />
        <button
          className="btn-send"
          onClick={sendMessage}
          disabled={!input.trim()}
        >
          ➤
        </button>
      </div>
    </>
  );
}
