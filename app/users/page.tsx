"use client";

import { useEffect, useState } from "react";
import Index from "../pages/Users/Index";
import { api } from "../lib/api";
import type { User } from "../lib/admin-types";

export default function UsersRoute() {
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => { api<User[]>("/api/users").then(setUsers).catch(() => window.location.assign("/login")).finally(() => setLoading(false)); }, []);
  if (loading) return <div className="min-h-screen flex items-center justify-center text-sm text-gray-500">Loading users…</div>;
  return <Index users={users} status={null}/>;
}
