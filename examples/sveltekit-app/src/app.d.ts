import type { Session } from "#lib/server/sessions.js";

declare global {
  namespace App {
    interface Locals {
      session?: Session;
      sessionId?: string;
    }
  }
}

export {};
