"use client";

import { useEffect, useState } from "react";
import Edit from "../pages/Profile/Edit";
import { api } from "../lib/api";
import type { Me } from "../lib/admin-types";

export default function ProfileRoute() {
  const [me, setMe] = useState<Me | null>(null);
  useEffect(() => { api<Me>("/api/auth/me").then(setMe).catch(() => window.location.assign("/login")); }, []);
  if (!me) return <div className="min-h-screen flex items-center justify-center text-sm text-gray-500">Loading profile…</div>;
  return <Edit user={me.user}/>;
}
