import type { PageServerLoad } from './$types';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { ChannelCredentials } from '@grpc/grpc-js';
import { Filter, SortField, SortOrder } from '#lib/grpc/types';
import {
	BACKEND_URL,
	DEFAULT_BROWSE_SORT_FIELD,
	DEFAULT_BROWSE_SORT_ORDER
} from '$app/env/private';
import { $enum } from 'ts-enum-util';
import logger from '#lib/logger';
import { ITEM_PER_PAGE } from '#lib/constants';
import { TagClient } from '#lib/grpc/tag.client';

const defaultBrowseSortOrder =
	(DEFAULT_BROWSE_SORT_ORDER ?? DEFAULT_BROWSE_SORT_FIELD == SortField.NAME)
		? SortOrder.ASCENDING
		: SortOrder.DESCENDING;

export const load: PageServerLoad = async ({ request, url, cookies, params, locals }) => {
	const id = parseInt(params.id ?? '');

	const searchParams = url.searchParams;
	const filter = $enum(Filter).getValueOrDefault(searchParams.get('filter'), Filter.UNKNOWN);
	const sort = $enum(SortField).getValueOrDefault(
		searchParams.get('sort'),
		DEFAULT_BROWSE_SORT_FIELD
	);
	const order = $enum(SortOrder).getValueOrDefault(
		searchParams.get('order'),
		defaultBrowseSortOrder
	);
	const page = parseInt(searchParams.get('page') ?? '0');
	const search = searchParams.get('search') ?? '';

	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new TagClient(transport);

	const call = await client.detail({
		user: locals.user.email,
		id: id,
		filter: filter,
		page: page,
		itemPerPage: ITEM_PER_PAGE,
		search: search,
		sort: sort,
		order: order
	});

	logger.debug(call.request, 'browse request');
	logger.debug(call.response, 'browse response');

	return { request: call.request, response: call.response };
};
