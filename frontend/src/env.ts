import { SortField, SortOrder } from '#lib/grpc/types.js';
import { defineEnvVars } from '@sveltejs/kit/env';
import { $enum } from 'ts-enum-util';

export const variables = defineEnvVars({
	BACKEND_URL: { schema: (input) => input ?? 'localhost:8972' },
	BETTER_AUTH_SECRET: { schema: (input) => input },
	BETTER_AUTH_URL: { schema: (input) => input },
	DEFAULT_BROWSE_SORT_FIELD: {
		schema: (input) => $enum(SortField).getValueOrDefault(input, SortField.CREATION_TIME)
	},
	DEFAULT_BROWSE_SORT_ORDER: {
		schema: (input) => $enum(SortOrder).getValueOrDefault(input)
	},
	DEFAULT_TAG_SORT_FIELD: {
		schema: (input) => $enum(SortField).getValueOrDefault(input, SortField.LAST_UPDATE)
	},
	DEFAULT_TAG_SORT_ORDER: {
		schema: (input) =>
			$enum(SortOrder).getValueOrDefault(
				input,
				DEFAULT_TAG_SORT_FIELD == SortField.NAME ? SortOrder.ASCENDING : SortOrder.DESCENDING
			)
	},
	HOMEPAGE: { schema: (input) => input ?? 'BROWSE' },
	MANGAWEB_DB: {
		schema: (input) => input ?? 'postgres://postgres:password@db:5432/postgres?sslmode=disable'
	},
	OIDC_CLIENT: { schema: (input) => input ?? 'mangaweb4' },
	OIDC_DISCOVERY_URL: {
		schema: (input) => input ?? 'http://oidc.localhost:5556/.well-known/openid-configuration'
	},
	OIDC_PROVIDER_ID: { schema: (input) => input ?? 'dex' },
	OIDC_SECRET: { schema: (input) => input ?? 'mangaweb4-secret' }
});
