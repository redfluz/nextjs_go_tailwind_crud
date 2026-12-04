"use client";

import { useEffect, useState } from "react";
import Index from "../pages/Roles/Index";
import { api } from "../lib/api";
import type { Role } from "../lib/admin-types";

export default function RolesRoute() {
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  useEffect(() => { api<Role[]>("/api/roles").then(setRoles).catch(() => window.location.assign("/login")).finally(() => setLoading(false)); }, []);
  if (loading) return <div className="min-h-screen flex items-center justify-center text-sm text-gray-500">Loading roles…</div>;
  return <Index roles={roles} status={null} error={null}/>;
}
