import { OIDC_PROVIDER_ID } from '$app/env/private';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ url }) => {
	return {
		providerId: OIDC_PROVIDER_ID ?? '',
		callbackURL: url.origin,
		errorCallbackURL: '/error'
	};
};
