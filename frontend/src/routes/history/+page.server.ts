import variables from '#lib/variables.server.ts';
import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import type { PageServerLoad } from './$types';
import { ChannelCredentials } from '@grpc/grpc-js';
import { HistoryClient } from '#lib/grpc/history.client.ts';
import { ITEM_PER_PAGE } from '#lib/constants.ts';

export const load: PageServerLoad = async ({ url, locals }) => {
	const transport = new GrpcTransport({
		host: variables().apiBasePath,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new HistoryClient(transport);

	const page = parseInt(url.searchParams.get('page') ?? '0');

	const call = await client.list({
		page: page,
		user: locals.user.email,
		itemPerPage: ITEM_PER_PAGE
	});

	return {
		request: call.request,
		response: call.response
	};
};
