import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import type { RequestHandler } from './$types';
import { ChannelCredentials } from '@grpc/grpc-js';
import { MangaClient } from '#lib/grpc/manga.client.ts';
import variables from '#lib/variables.server.ts';
import logger from '#lib/logger.ts';

export const GET: RequestHandler = async ({ request, locals }) => {
	const transport = new GrpcTransport({
		host: variables().apiBasePath,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new MangaClient(transport);
	const url = new URL(request.url);

	const id = parseInt(url.searchParams.get('id') ?? '') ?? 0;
	const page = Number.parseInt(url.searchParams.get('page') ?? '') ?? 0;

	const { response } = await client.setProgress({ id: id, user: locals.user.email, page });

	return new Response(JSON.stringify(response));
};
