import type { PageServerLoad } from './$types';
import variables from '#lib/variables.server';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { ChannelCredentials } from '@grpc/grpc-js';
import { MangaClient } from '#lib/grpc/manga.client';
import { Filter, SortField, SortOrder } from '#lib/grpc/types';
import { $enum } from 'ts-enum-util';
import logger from '#lib/logger';
import {
	BACKEND_URL,
	DEFAULT_BROWSE_SORT_FIELD,
	DEFAULT_BROWSE_SORT_ORDER
} from '$app/env/private';

const defaultBrowseSortOrder =
	(DEFAULT_BROWSE_SORT_ORDER ?? DEFAULT_BROWSE_SORT_FIELD == SortField.NAME)
		? SortOrder.ASCENDING
		: SortOrder.DESCENDING;

function createDefaultRequest(): {
	user: string;
	filter: Filter;
	item_per_page: number;
	order: SortOrder;
	page: number;
	search: string;
	sort: SortField;
} {
	const v = variables();

	return {
		user: '',
		filter: Filter.UNKNOWN,
		item_per_page: 30,
		order: defaultBrowseSortOrder,
		page: 0,
		search: '',
		sort: DEFAULT_BROWSE_SORT_FIELD
	};
}

export const load: PageServerLoad = async ({ url, locals }) => {
	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new MangaClient(transport);

	const req = createDefaultRequest();
	let { filter, order, page, search, sort } = req;
	const item_per_page = req.item_per_page;

	const params = url.searchParams;
	if (params.has('filter')) {
		filter = $enum(Filter).getValueOrDefault(params.get('filter'), Filter.UNKNOWN);
	}

	if (params.has('sort')) {
		sort = $enum(SortField).getValueOrDefault(params.get('sort'), SortField.NAME);
	}

	if (params.has('order')) {
		order = $enum(SortOrder).getValueOrDefault(params.get('order'), SortOrder.ASCENDING);
	}

	if (params.has('page')) {
		const v = params.get('page');
		if (v != null) {
			page = parseInt(v);
		}
	}

	if (params.has('search')) {
		const v = params.get('search');
		if (v != null) {
			search = v;
		}
	}

	logger.debug(locals.user.email);

	const call = await client.list({
		user: locals.user.email,
		filter: filter,
		page: page,
		itemPerPage: item_per_page,
		search: search,
		sort: sort,
		order: order
	});

	logger.debug(call.request, 'browse request');
	logger.debug(call.response, 'browse response');

	return { request: call.request, response: call.response };
};
