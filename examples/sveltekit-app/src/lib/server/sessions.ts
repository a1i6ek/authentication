import { randomBytes } from 'node:crypto';

/** One signed-in person: what the page shows, and the tokens it calls with, kept on the server. */
export type Session = {
	email: string;
	accessToken: string;
	idToken: string;
	expires: number;
};

const sessions = new Map<string, Session>();

export function create(session: Session): string {
	const id = randomBytes(32).toString('base64url');
	sessions.set(id, session);
	return id;
}

export function find(id: string | undefined): Session | undefined {
	if (!id) return undefined;
	const session = sessions.get(id);
	if (session && session.expires < Date.now()) {
		sessions.delete(id);
		return undefined;
	}
	return session;
}

export function end(id: string | undefined): void {
	if (id) sessions.delete(id);
}
