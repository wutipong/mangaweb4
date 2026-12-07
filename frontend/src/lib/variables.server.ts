import {
	DEFAULT_BROWSE_SORT_FIELD,
	DEFAULT_BROWSE_SORT_ORDER,
	DEFAULT_TAG_SORT_FIELD,
	DEFAULT_TAG_SORT_ORDER,
	BACKEND_URL,
	HOMEPAGE,
	OIDC_ENABLE,
	OIDC_CLIENT,
	OIDC_SECRET,
	OIDC_AUTHORIZE,
	OIDC_TOKEN,
	OIDC_ISSUER,
	OIDC_JWKS,
	OIDC_LOGOUT
} from '$app/env/private';

import { $enum } from 'ts-enum-util';
import { SortField, SortOrder } from './grpc/types';

let variables: {
	apiBasePath: string;
	homepage: string;

	defaultBrowseSortField: SortField;
	defaultBrowseSortOrder: SortOrder;

	defaultTagSortField: SortField;
	defaultTagSortOrder: SortOrder;

	oidcEnable: boolean;
	oidc: {
		client: string;
		secret: string;
		auth: string;
		token: string;
		issuer: string;
		jwks: string;
		logout: string;
	};
} | null = null;

export default function getVariables() {
	if (variables != null) return variables;

	const defaultBrowseSortField = $enum(SortField).getValueOrDefault(
		DEFAULT_BROWSE_SORT_FIELD,
		SortField.CREATION_TIME
	);
	const defaultBrowseSortOrder = $enum(SortOrder).getValueOrDefault(
		DEFAULT_BROWSE_SORT_ORDER,
		defaultBrowseSortField == SortField.NAME ? SortOrder.ASCENDING : SortOrder.DESCENDING
	);
	const defaultTagSortField = $enum(SortField).getValueOrDefault(
		DEFAULT_TAG_SORT_FIELD,
		SortField.LAST_UPDATE
	);
	const defaultTagSortOrder = $enum(SortOrder).getValueOrDefault(
		DEFAULT_TAG_SORT_ORDER,
		defaultBrowseSortField == SortField.NAME ? SortOrder.ASCENDING : SortOrder.DESCENDING
	);

	variables = {
		apiBasePath: BACKEND_URL ?? 'localhost:8972',
		homepage: HOMEPAGE ?? 'BROWSE',

		defaultBrowseSortField,
		defaultBrowseSortOrder,

		defaultTagSortField,
		defaultTagSortOrder,

		oidcEnable: OIDC_ENABLE ? OIDC_ENABLE == 'true' : false,
		oidc: {
			client: OIDC_CLIENT ?? '',
			secret: OIDC_SECRET ?? '',
			auth: OIDC_AUTHORIZE ?? '',
			token: OIDC_TOKEN ?? '',
			issuer: OIDC_ISSUER ?? '',
			jwks: OIDC_JWKS ?? '',
			logout: OIDC_LOGOUT ?? ''
		}
	};

	return variables;
}
