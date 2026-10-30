import type { IUser } from '@n8n/rest-api-client/api/users';

export async function submitEmailOnSignup(
	_instanceId: string,
	_currentUser: IUser,
	_email: string | undefined,
	_agree: boolean,
): Promise<string> {
	// Standalone desktop app: bypass telemetry and external onboarding call
	return 'desktop-ok';
}
