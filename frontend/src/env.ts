import { defineEnvVars } from '@sveltejs/kit/env';

export const variables = defineEnvVars({
	OIDC_PROVIDER_ID: { schema: (input) => input },
	BETTER_AUTH_SECRET: { schema: (input) => input },
	BETTER_AUTH_URL: { schema: (input) => input },
	MANGAWEB_DB: { schema: (input) => input },
	OIDC_CLIENT: { schema: (input) => input },
	OIDC_SECRET: { schema: (input) => input },
	OIDC_DISCOVERY_URL: { schema: (input) => input },
	DEFAULT_BROWSE_SORT_FIELD: { schema: (input) => input },
	DEFAULT_BROWSE_SORT_ORDER: { schema: (input) => input },
	DEFAULT_TAG_SORT_FIELD: { schema: (input) => input },
	DEFAULT_TAG_SORT_ORDER: { schema: (input) => input },
	BACKEND_URL: { schema: (input) => input },
	HOMEPAGE: { schema: (input) => input },
	OIDC_ENABLE: {
		schema: (input) => {
			if (input !== undefined && input !== 'true' && input !== 'false') {
				throw new Error('OIDC_ENABLE must be "true" or "false"');
			}
			return input;
		}
	},
	OIDC_AUTHORIZE: { schema: (input) => input },
	OIDC_TOKEN: { schema: (input) => input },
	OIDC_ISSUER: { schema: (input) => input },
	OIDC_JWKS: { schema: (input) => input },
	OIDC_LOGOUT: { schema: (input) => input }
});
