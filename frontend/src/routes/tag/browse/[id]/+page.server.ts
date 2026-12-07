import type { PageServerLoad } from './$types';
import variables from '#lib/variables.server.ts';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import { ChannelCredentials } from '@grpc/grpc-js';
import { Filter, SortField, SortOrder } from '#lib/grpc/types.ts';
import { $enum } from 'ts-enum-util';
import logger from '#lib/logger.ts';
import { ITEM_PER_PAGE } from '#lib/constants.ts';
import { TagClient } from '#lib/grpc/tag.client.ts';

export const load: PageServerLoad = async ({ request, url, cookies, params, locals }) => {
	const id = parseInt(params.id ?? '');

	const searchParams = url.searchParams;
	const filter = $enum(Filter).getValueOrDefault(searchParams.get('filter'), Filter.UNKNOWN);
	const sort = $enum(SortField).getValueOrDefault(
		searchParams.get('sort'),
		variables().defaultBrowseSortField
	);
	const order = $enum(SortOrder).getValueOrDefault(
		searchParams.get('order'),
		variables().defaultBrowseSortOrder
	);
	const page = parseInt(searchParams.get('page') ?? '0');
	const search = searchParams.get('search') ?? '';

	const transport = new GrpcTransport({
		host: variables().apiBasePath,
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
