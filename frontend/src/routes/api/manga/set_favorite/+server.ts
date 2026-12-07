import { GrpcTransport } from '@protobuf-ts/grpc-transport';
import type { RequestHandler } from './$types';
import { ChannelCredentials } from '@grpc/grpc-js';
import { MangaClient } from '#lib/grpc/manga.client';
import { error } from '@sveltejs/kit';
import { BACKEND_URL } from '$app/env/private';

export const GET: RequestHandler = async ({ url, locals }) => {
	const transport = new GrpcTransport({
		host: BACKEND_URL,
		channelCredentials: ChannelCredentials.createInsecure()
	});

	const client = new MangaClient(transport);
	const user = locals.user;
	const favorite = url.searchParams.get('favorite')?.toLocaleLowerCase() == 'true';
	const id = parseInt(url.searchParams.get('id') ?? '');

	if (id == 0 || Number.isNaN(id)) {
		error(404);
	}

	const { response } = await client.setFavorite({
		id: id,
		user: user.email,
		favorite
	});

	return new Response(JSON.stringify(response));
};
