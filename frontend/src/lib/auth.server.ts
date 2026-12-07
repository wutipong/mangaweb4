import { betterAuth } from 'better-auth';
import { PostgresDialect } from 'kysely';
import { Pool } from 'pg';

import {
	BETTER_AUTH_SECRET,
	BETTER_AUTH_URL,
	MANGAWEB_AUTH_DB,
	OIDC_PROVIDER_ID,
	OIDC_CLIENT,
	OIDC_SECRET,
	OIDC_DISCOVERY_URL
} from '$app/env/private';

import { sveltekitCookies } from 'better-auth/svelte-kit';
import { getRequestEvent } from '$app/server';
import { genericOAuth } from 'better-auth/plugins';
import { apiKey } from '@better-auth/api-key';
import { admin } from 'better-auth/plugins';
import 'dotenv/config';

// Create a safe build-time / initial module load validation proxy
export const auth = betterAuth({
	// Use process.env as a fallback because $env/dynamic/private is sometimes blank during early module evaluation
	secret: BETTER_AUTH_SECRET || 'placeholder_secret_for_build_step_only',
	baseURL: BETTER_AUTH_URL || 'http://localhost:5173',
	database: {
		dialect: new PostgresDialect({
			pool: new Pool({
				connectionString: MANGAWEB_AUTH_DB || 'postgresql://localhost:5432/placeholder'
			})
		}),
		type: 'postgres',
		schemaName: 'auth',
		transaction: true
	},
	plugins: [
		admin(),
		sveltekitCookies(getRequestEvent),
		apiKey({
			rateLimit: { enabled: false },
			enableSessionForAPIKeys: true
		}),
		genericOAuth({
			config: [
				{
					providerId: OIDC_PROVIDER_ID || 'placeholder-provider',
					clientId: OIDC_CLIENT || 'placeholder-client',
					clientSecret: OIDC_SECRET || 'placeholder-secret',
					discoveryUrl: OIDC_DISCOVERY_URL || 'http://placehodler-config',
					scopes: ['openid', 'email', 'profile']
				}
			]
		})
	]
});
