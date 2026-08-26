import { useEffect, useState } from "react";
import axios from "axios";

const API = "http://localhost:8080";

export default function UserList({ user, activeUser, onSelectUser }) {
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchUsers();
  }, []);

  const fetchUsers = async () => {
    try {
      const res = await axios.get(`${API}/users`, {
        headers: { Authorization: user.token },
      });
      setUsers(res.data || []);
    } catch (err) {
      console.error("Failed to fetch users:", err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="sidebar">
      {/* Header */}
      <div className="sidebar-header">
        <div>
          <h2>💬 GoChat</h2>
          <span>@{user.username}</span>
        </div>
      </div>

      {/* User List */}
      <div className="user-list">
        {loading ? (
          <p style={{ color: "#6b7280", padding: "16px", fontSize: "14px" }}>
            Loading users...
          </p>
        ) : users.length === 0 ? (
          <p style={{ color: "#6b7280", padding: "16px", fontSize: "14px" }}>
            Belum ada user lain terdaftar.
          </p>
        ) : (
          users.map((u) => (
            <div
              key={u.id}
              className={`user-item ${activeUser?.id === u.id ? "active" : ""}`}
              onClick={() => onSelectUser(u)}
            >
              <div className="user-avatar">
                {u.username.charAt(0).toUpperCase()}
              </div>
              <div className="user-name">{u.username}</div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
