"use client";

import type { NavPage } from "../lib/admin-types";
import { useEffect, useState } from "react";
import { api } from "../lib/api";
import type { Me } from "../lib/admin-types";

export interface AuthUser { id: number; name: string; email: string }
export interface UnreadMessageNotice { messageId: number; senderId: number; senderName: string; preview: string; createdAt: string }
export interface NavEntry extends NavPage { can_add: boolean; can_update: boolean; can_remove: boolean }
export interface SharedProps { name: string; status: string | null; error: string | null; auth: { user: AuthUser | null; abilities: string[]; roles: string[]; nav: NavEntry[]; unread_message_count: number } }

const defaultNav: NavEntry[] = [
  { name: "Users", route_path: "/users", icon: "layout-list", can_read: true, can_add: true, can_update: true, can_remove: true },
  { name: "Roles", route_path: "/roles", icon: "shield-check", can_read: true, can_add: true, can_update: true, can_remove: true },
  { name: "Pages", route_path: "/pages", icon: "book-open", can_read: true, can_add: true, can_update: true, can_remove: true },
  { name: "Page Permissions", route_path: "/page-permissions", icon: "key-round", can_read: true, can_add: false, can_update: true, can_remove: false },
  { name: "Activity", route_path: "/activity", icon: "activity", can_read: true, can_add: false, can_update: false, can_remove: false },
];

export function useAbilities(): string[] { return []; }
export function useCan() { return (_ability: string) => true; }
let adminIdentityRequest: Promise<Me> | null = null;
function loadAdminIdentity(): Promise<Me> {
  if (!adminIdentityRequest) {
    adminIdentityRequest = api<Me>("/api/auth/me").catch((error) => {
      adminIdentityRequest = null;
      throw error;
    });
  }
  return adminIdentityRequest;
}
function useAdminIdentity() {
  const [me, setMe] = useState<Me | null>(null);
  useEffect(() => { void loadAdminIdentity().then(setMe).catch(() => undefined); }, []);
  return me;
}
export function useAuthUser(): AuthUser | null { return useAdminIdentity()?.user ?? null; }
export function useRoles(): string[] { const me = useAdminIdentity(); return me?.role ? [me.role] : []; }
export function useIsAdmin(): boolean { return useAdminIdentity()?.is_admin ?? false; }
export function useNav(): NavEntry[] { return (useAdminIdentity()?.nav as NavEntry[] | undefined) ?? defaultNav; }
export interface PageAccess { route_path: string; can_read: boolean; can_add: boolean; can_update: boolean; can_remove: boolean }
export function usePageAccess(routePath: string): PageAccess | null {
  const [access, setAccess] = useState<PageAccess | null>(null);
  useEffect(() => {
    void api<PageAccess>(`/api/pages/access?route=${encodeURIComponent(routePath)}`)
      .then(setAccess)
      .catch(() => setAccess(null));
  }, [routePath]);
  return access;
}
export function useMessageNotifications(): { unreadCount: number; messages: UnreadMessageNotice[] } {
  const [unreadCount, setUnreadCount] = useState(0);
  const [messages, setMessages] = useState<UnreadMessageNotice[]>([]);

  useEffect(() => {
    let socket: WebSocket | null = null;
    let reconnectTimer = 0;
    let reconnectDelay = 500;
    let disposed = false;
    let audioContext: AudioContext | null = null;

    const unlockSound = () => {
      try {
        audioContext ??= new AudioContext();
        if (audioContext.state === "suspended") void audioContext.resume();
      } catch {
        audioContext = null;
      }
    };
    window.addEventListener("pointerdown", unlockSound, { once: true });
    window.addEventListener("keydown", unlockSound, { once: true });

    const playMessageSound = () => {
      if (!audioContext || audioContext.state !== "running") return;
      const now = audioContext.currentTime;
      const oscillator = audioContext.createOscillator();
      const volume = audioContext.createGain();
      oscillator.type = "sine";
      oscillator.frequency.setValueAtTime(880, now);
      oscillator.frequency.setValueAtTime(660, now + 0.11);
      volume.gain.setValueAtTime(0.0001, now);
      volume.gain.exponentialRampToValueAtTime(0.12, now + 0.015);
      volume.gain.exponentialRampToValueAtTime(0.0001, now + 0.25);
      oscillator.connect(volume);
      volume.connect(audioContext.destination);
      oscillator.start(now);
      oscillator.stop(now + 0.26);
    };

    const notificationURL = () => {
      const url = process.env.NEXT_PUBLIC_REALTIME_URL
        ? new URL(process.env.NEXT_PUBLIC_REALTIME_URL)
        : new URL("/ws/notifications", `${window.location.protocol === "https:" ? "wss:" : "ws:"}//${window.location.hostname}:8081`);
      url.pathname = "/ws/notifications";
      url.search = "";
      const activeChat = window.location.pathname.match(/^\/messages\/(\d+)(?:\/|$)/);
      if (activeChat) url.searchParams.set("active_contact", activeChat[1]);
      return url;
    };

    const connect = () => {
      if (disposed) return;
      socket = new WebSocket(notificationURL());
      socket.addEventListener("open", () => { reconnectDelay = 500; });
      socket.addEventListener("message", (event) => {
        try {
          const update = JSON.parse(event.data) as {
            type?: string;
            unread_count?: number;
            notify?: boolean;
            messages?: { message_id: number; sender_id: number; sender_name: string; preview: string; created_at: string }[];
          };
          if (update.type !== "unread.count" || typeof update.unread_count !== "number") return;
          setUnreadCount(update.unread_count);
          setMessages((update.messages ?? []).map((message) => ({
            messageId: message.message_id,
            senderId: message.sender_id,
            senderName: message.sender_name,
            preview: message.preview,
            createdAt: message.created_at,
          })));
          if (update.notify) playMessageSound();
        } catch {
          // Ignore malformed notification frames.
        }
      });
      socket.addEventListener("close", () => {
        if (disposed) return;
        reconnectTimer = window.setTimeout(connect, reconnectDelay);
        reconnectDelay = Math.min(reconnectDelay * 2, 10000);
      });
    };

    void loadAdminIdentity()
      .then((identity) => {
        if (disposed) return;
        if (!/^\/messages\/\d+(?:\/|$)/.test(window.location.pathname)) {
          setUnreadCount(identity.unread_count);
        }
        connect();
      })
      .catch(() => undefined);

    return () => {
      disposed = true;
      window.clearTimeout(reconnectTimer);
      window.removeEventListener("pointerdown", unlockSound);
      window.removeEventListener("keydown", unlockSound);
      socket?.close();
      void audioContext?.close();
    };
  }, []);

  return { unreadCount, messages };
}
