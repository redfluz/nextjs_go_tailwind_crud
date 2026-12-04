"use client";

import { useEffect, useState } from "react";
import Edit from "../../../pages/Pages/Edit";
import { api } from "../../../lib/api";
import type { Page } from "../../../lib/admin-types";

export default function EditPageRoute({ id }: { id: string }) {
  const [page, setPage] = useState<Page | null>(null);
  useEffect(() => { api<Page[]>("/api/pages").then((pages) => setPage(pages.find((item) => item.id === Number(id)) ?? null)).catch(() => window.location.assign("/login")); }, [id]);
  if (!page) return <div className="min-h-screen flex items-center justify-center text-sm text-gray-500">Loading page…</div>;
  return <Edit page={page}/>;
}
