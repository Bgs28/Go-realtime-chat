import { useState } from "react";
import UserList from "../components/UserList";
import MessageBox from "../components/MessageBox";

export default function Chat({ user, onLogout }) {
  const [activeUser, setActiveUser] = useState(null);

  return (
    <div className="chat-container">
      {/* Sidebar — daftar user */}
      <UserList
        user={user}
        activeUser={activeUser}
        onSelectUser={setActiveUser}
      />

      {/* Area kanan — chat atau placeholder */}
      <div className="chat-area">
        {activeUser ? (
          <MessageBox user={user} activeUser={activeUser} />
        ) : (
          <div className="chat-placeholder">
            <span>💬</span>
            <p>Pilih user untuk mulai chat</p>
          </div>
        )}
      </div>

      {/* Tombol logout — pojok kanan atas */}
      <button
        className="btn-logout"
        style={{ position: "absolute", top: 20, right: 24 }}
        onClick={onLogout}
      >
        Logout
      </button>
    </div>
  );
}
