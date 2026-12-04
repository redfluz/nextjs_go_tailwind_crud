"use client";

import { useEffect, useState } from "react";
import Index from "../pages/Messages/Index";
import { api } from "../lib/api";

type User = { id: number; name: string; email: string };
type RecentUser = { user: User; unread_count: number; last_message: { message: string | null; attachment_type: string | null; created_at: string } | null };

export default function MessagesRoute() {
  const [recentUsers, setRecentUsers] = useState<RecentUser[]>([]);
  const [allUsers, setAllUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    api<{ recent_users: User[]; all_users: User[] }>("/api/messages").then((result) => {
      setRecentUsers(result.recent_users.map((user) => ({ user, unread_count: 0, last_message: null })));
      setAllUsers(result.all_users);
    }).catch(() => window.location.assign("/login")).finally(() => setLoading(false));
  }, []);
  if (loading) return <div className="min-h-screen flex items-center justify-center text-sm text-gray-500">Loading messages…</div>;
  return <Index recent_users={recentUsers} all_users={allUsers} status={null} error={null}/>;
}
