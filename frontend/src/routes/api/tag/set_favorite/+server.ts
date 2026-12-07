import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import type { RequestHandler } from './$types';
import { ChannelCredentials } from '@grpc/grpc-js';
import { TagClient } from '#lib/grpc/tag.client';
import { BACKEND_URL } from '$app/env/private';

export const GET: RequestHandler = async ({ request, locals }) => {
	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new TagClient(transport);
	const url = new URL(request.url);

	const favorite = url.searchParams.get('favorite')?.toLowerCase() == 'true';
	const id = parseInt(url.searchParams.get('id') ?? '');
	const { response } = await client.setFavorite({ id: id, user: locals.user.email, favorite });

	return new Response(JSON.stringify(response));
};
