import { useState } from "react";
import axios from "axios";
import "../App.css";

const API = "http://localhost:8080";

export default function Auth({ onLogin }) {
  const [isLogin, setIsLogin] = useState(true);
  const [form, setForm] = useState({ username: "", password: "" });
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setLoading(true);

    try {
      if (isLogin) {
        const res = await axios.post(`${API}/login`, form);
        onLogin({
          token: res.data.token,
          userID: res.data.user_id,
          username: res.data.username,
        });
      } else {
        await axios.post(`${API}/register`, form);
        setIsLogin(true);
        setError("Register berhasil! Silakan login.");
        setForm({ username: "", password: "" });
      }
    } catch (err) {
      setError(err.response?.data?.error || "Something went wrong");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="auth-container">
      <div className="auth-box">
        {/* Header */}
        <div className="auth-header">
          <h1>💬 GoChat</h1>
          <p>Realtime Direct Message App</p>
        </div>

        {/* Toggle */}
        <div className="auth-toggle">
          <button
            className={isLogin ? "active" : ""}
            onClick={() => {
              setIsLogin(true);
              setError("");
            }}
          >
            Login
          </button>
          <button
            className={!isLogin ? "active" : ""}
            onClick={() => {
              setIsLogin(false);
              setError("");
            }}
          >
            Register
          </button>
        </div>

        {/* Form */}
        <form onSubmit={handleSubmit} className="auth-form">
          <div className="form-group">
            <label>Username</label>
            <input
              type="text"
              name="username"
              value={form.username}
              onChange={handleChange}
              placeholder="Masukkan username"
              autoComplete="off"
            />
          </div>

          <div className="form-group">
            <label>Password</label>
            <input
              type="password"
              name="password"
              value={form.password}
              onChange={handleChange}
              placeholder="Masukkan password"
            />
          </div>

          {error && (
            <p
              className={
                error.includes("berhasil") ? "success-msg" : "error-msg"
              }
            >
              {error}
            </p>
          )}

          <button type="submit" className="btn-submit" disabled={loading}>
            {loading ? "Loading..." : isLogin ? "Login" : "Register"}
          </button>
        </form>
      </div>
    </div>
  );
}
